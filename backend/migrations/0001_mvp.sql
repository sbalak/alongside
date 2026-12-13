-- Alongside MVP schema (squashed). Fresh DEV databases apply only this file.
-- Do not edit in place for PROD — add a new numbered migration after launch.

CREATE TABLE dbo.Users (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_Users PRIMARY KEY,
    Email nvarchar(320) NOT NULL,
    DisplayName nvarchar(150) NULL,
    PasswordHash nvarchar(100) NULL,
    CreatedAtUtc datetime2 NOT NULL,
    UpdatedAtUtc datetime2 NOT NULL,
    IsActive bit NOT NULL CONSTRAINT DF_Users_IsActive DEFAULT 1,
    CONSTRAINT UQ_Users_Email UNIQUE (Email)
);

CREATE TABLE dbo.Families (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_Families PRIMARY KEY,
    Name nvarchar(150) NULL,
    TimeZone nvarchar(100) NOT NULL,
    CreatedAtUtc datetime2 NOT NULL,
    UpdatedAtUtc datetime2 NOT NULL
);

CREATE TABLE dbo.FamilyMembers (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_FamilyMembers PRIMARY KEY,
    FamilyId uniqueidentifier NOT NULL,
    UserId uniqueidentifier NOT NULL,
    Role nvarchar(30) NOT NULL,
    CreatedAtUtc datetime2 NOT NULL,
    CONSTRAINT FK_FamilyMembers_Family FOREIGN KEY (FamilyId) REFERENCES dbo.Families (Id),
    CONSTRAINT FK_FamilyMembers_User FOREIGN KEY (UserId) REFERENCES dbo.Users (Id),
    CONSTRAINT UQ_FamilyMembers_Family_User UNIQUE (FamilyId, UserId),
    CONSTRAINT CK_FamilyMembers_Role CHECK (Role IN (N'owner', N'parent', N'guardian'))
);

CREATE INDEX IX_FamilyMembers_UserId ON dbo.FamilyMembers (UserId);

CREATE TABLE dbo.Children (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_Children PRIMARY KEY,
    FamilyId uniqueidentifier NOT NULL,
    Name nvarchar(100) NOT NULL,
    DateOfBirth date NOT NULL,
    Gender nvarchar(30) NULL,
    CreatedAtUtc datetime2 NOT NULL,
    UpdatedAtUtc datetime2 NOT NULL,
    IsActive bit NOT NULL CONSTRAINT DF_Children_IsActive DEFAULT 1,
    CONSTRAINT FK_Children_Family FOREIGN KEY (FamilyId) REFERENCES dbo.Families (Id),
    CONSTRAINT CK_Children_Gender CHECK (
        Gender IS NULL OR Gender IN (N'male', N'female', N'other', N'prefer_not_to_say', N'not_specified')
    )
);

CREATE INDEX IX_Children_FamilyId ON dbo.Children (FamilyId, CreatedAtUtc);

CREATE TABLE dbo.ChildInterests (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_ChildInterests PRIMARY KEY,
    ChildId uniqueidentifier NOT NULL,
    Name nvarchar(100) NOT NULL,
    NormalizedName nvarchar(100) NOT NULL,
    IsActive bit NOT NULL CONSTRAINT DF_ChildInterests_IsActive DEFAULT 1,
    CreatedAtUtc datetime2 NOT NULL,
    CONSTRAINT FK_ChildInterests_Child FOREIGN KEY (ChildId) REFERENCES dbo.Children (Id),
    CONSTRAINT UQ_ChildInterests_Child_Name UNIQUE (ChildId, NormalizedName)
);

CREATE TABLE dbo.Sessions (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_Sessions PRIMARY KEY,
    UserId uniqueidentifier NOT NULL,
    TokenHash binary(32) NOT NULL,
    CreatedAtUtc datetime2 NOT NULL,
    ExpiresAtUtc datetime2 NOT NULL,
    CONSTRAINT FK_Sessions_User FOREIGN KEY (UserId) REFERENCES dbo.Users (Id),
    CONSTRAINT UQ_Sessions_TokenHash UNIQUE (TokenHash)
);

CREATE TABLE dbo.ChildRhythmSlots (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_ChildRhythmSlots PRIMARY KEY,
    ChildId uniqueidentifier NOT NULL,
    Position tinyint NOT NULL,
    SlotType nvarchar(30) NOT NULL,
    LearningWorld nvarchar(50) NULL,
    PinnedWeekday tinyint NULL,
    UpdatedAtUtc datetime2 NOT NULL,
    CONSTRAINT FK_ChildRhythmSlots_Child FOREIGN KEY (ChildId) REFERENCES dbo.Children (Id),
    CONSTRAINT UQ_ChildRhythmSlots_Child_Position UNIQUE (ChildId, Position),
    CONSTRAINT CK_ChildRhythmSlots_Position CHECK (Position BETWEEN 1 AND 7),
    CONSTRAINT CK_ChildRhythmSlots_SlotType CHECK (SlotType IN (N'learning_world', N'child_interest')),
    CONSTRAINT CK_ChildRhythmSlots_World CHECK (
        (SlotType = N'child_interest' AND LearningWorld IS NULL)
        OR (
            SlotType = N'learning_world'
            AND LearningWorld IN (
                N'the-human-world',
                N'the-world-of-machines',
                N'the-world-of-stories-and-history',
                N'the-world-of-numbers',
                N'the-world-around-us',
                N'the-human-society'
            )
        )
    ),
    CONSTRAINT CK_ChildRhythmSlots_Weekday CHECK (PinnedWeekday IS NULL OR PinnedWeekday BETWEEN 0 AND 6)
);

CREATE UNIQUE INDEX UX_ChildRhythmSlots_Child_PinnedWeekday
    ON dbo.ChildRhythmSlots (ChildId, PinnedWeekday)
    WHERE PinnedWeekday IS NOT NULL;

CREATE TABLE dbo.Topics (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_Topics PRIMARY KEY,
    Slug nvarchar(200) NOT NULL,
    AgeWindow nvarchar(20) NOT NULL,
    LearningWorld nvarchar(50) NOT NULL,
    Subject nvarchar(100) NOT NULL,
    Title nvarchar(200) NOT NULL,
    Summary nvarchar(500) NOT NULL,
    WhyReal nvarchar(500) NULL,
    WhatToNotice nvarchar(500) NULL,
    Status nvarchar(20) NOT NULL CONSTRAINT DF_Topics_Status DEFAULT N'approved',
    GenerationProvider nvarchar(50) NULL,
    GenerationModel nvarchar(100) NULL,
    GeneratedAtUtc datetime2 NULL,
    IsActive bit NOT NULL CONSTRAINT DF_Topics_IsActive DEFAULT 1,
    CreatedAtUtc datetime2 NOT NULL,
    UpdatedAtUtc datetime2 NOT NULL,
    CONSTRAINT UQ_Topics_Slug UNIQUE (Slug),
    CONSTRAINT CK_Topics_LearningWorld CHECK (
        LearningWorld IN (
            N'the-human-world',
            N'the-world-of-machines',
            N'the-world-of-stories-and-history',
            N'the-world-of-numbers',
            N'the-world-around-us',
            N'the-human-society'
        )
    ),
    CONSTRAINT CK_Topics_Status CHECK (Status IN (N'draft', N'approved', N'rejected'))
);

CREATE INDEX IX_Topics_Window_World ON dbo.Topics (IsActive, AgeWindow, LearningWorld);
CREATE INDEX IX_Topics_Status_Window ON dbo.Topics (Status, IsActive, AgeWindow, LearningWorld);

CREATE TABLE dbo.ChildTopicEvents (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_ChildTopicEvents PRIMARY KEY,
    ChildId uniqueidentifier NOT NULL,
    TopicId uniqueidentifier NOT NULL,
    LocalDate date NOT NULL,
    EventType nvarchar(30) NOT NULL,
    ReasonNote nvarchar(500) NULL,
    CreatedAtUtc datetime2 NOT NULL,
    CONSTRAINT FK_ChildTopicEvents_Child FOREIGN KEY (ChildId) REFERENCES dbo.Children (Id),
    CONSTRAINT FK_ChildTopicEvents_Topic FOREIGN KEY (TopicId) REFERENCES dbo.Topics (Id),
    CONSTRAINT CK_ChildTopicEvents_EventType CHECK (
        EventType IN (
            N'suggested',
            N'explored',
            N'too_advanced',
            N'too_easy',
            N'already_knows',
            N'deferred',
            N'replaced',
            N'response_engaged',
            N'response_restless',
            N'response_unmoved',
            N'not_interested'
        )
    )
);

CREATE INDEX IX_ChildTopicEvents_Child_Date ON dbo.ChildTopicEvents (ChildId, LocalDate, CreatedAtUtc);
CREATE INDEX IX_ChildTopicEvents_Child_Topic ON dbo.ChildTopicEvents (ChildId, TopicId, CreatedAtUtc);

CREATE TABLE dbo.TopicLessons (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_TopicLessons PRIMARY KEY,
    TopicId uniqueidentifier NOT NULL,
    AgeBand nvarchar(30) NOT NULL,
    Locale nvarchar(10) NOT NULL,
    PromptVersion nvarchar(20) NOT NULL,
    ContentJson nvarchar(max) NOT NULL,
    GeneratedAtUtc datetime2 NOT NULL,
    UpdatedAtUtc datetime2 NOT NULL,
    GenerationProvider nvarchar(50) NULL,
    GenerationModel nvarchar(100) NULL,
    CONSTRAINT FK_TopicLessons_Topic FOREIGN KEY (TopicId) REFERENCES dbo.Topics (Id) ON DELETE CASCADE,
    CONSTRAINT CK_TopicLessons_ContentJson CHECK (ISJSON(ContentJson) = 1)
);

CREATE UNIQUE INDEX UX_TopicLessons_CacheKey
    ON dbo.TopicLessons (TopicId, AgeBand, Locale, PromptVersion);

CREATE TABLE dbo.JournalEntries (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_JournalEntries PRIMARY KEY,
    ChildId uniqueidentifier NOT NULL,
    TopicId uniqueidentifier NULL,
    SessionDate date NOT NULL,
    Title nvarchar(200) NULL,
    ChildQuestions nvarchar(max) NULL,
    InterestingMoment nvarchar(max) NULL,
    Discovery nvarchar(max) NULL,
    ActivityNotes nvarchar(max) NULL,
    WhatSurprisedUs nvarchar(max) NULL,
    ParentReflection nvarchar(max) NULL,
    NextQuestion nvarchar(max) NULL,
    CreatedAtUtc datetime2 NOT NULL,
    UpdatedAtUtc datetime2 NOT NULL,
    CONSTRAINT FK_JournalEntries_Child FOREIGN KEY (ChildId) REFERENCES dbo.Children (Id) ON DELETE CASCADE,
    CONSTRAINT FK_JournalEntries_Topic FOREIGN KEY (TopicId) REFERENCES dbo.Topics (Id)
);

CREATE INDEX IX_JournalEntries_Child_Date
    ON dbo.JournalEntries (ChildId, SessionDate DESC, CreatedAtUtc DESC);

CREATE TABLE dbo.MagicLinkTokens (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_MagicLinkTokens PRIMARY KEY,
    Email nvarchar(320) NOT NULL,
    TokenHash binary(32) NOT NULL,
    TimeZone nvarchar(100) NOT NULL,
    CreatedAtUtc datetime2 NOT NULL,
    ExpiresAtUtc datetime2 NOT NULL,
    ConsumedAtUtc datetime2 NULL,
    CONSTRAINT UQ_MagicLinkTokens_TokenHash UNIQUE (TokenHash)
);

CREATE INDEX IX_MagicLinkTokens_Email_Created
    ON dbo.MagicLinkTokens (Email, CreatedAtUtc DESC);

CREATE TABLE dbo.FamilyParentInvites (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_FamilyParentInvites PRIMARY KEY,
    FamilyId uniqueidentifier NOT NULL,
    Email nvarchar(320) NOT NULL,
    InvitedByUserId uniqueidentifier NOT NULL,
    TokenHash binary(32) NOT NULL,
    Role nvarchar(30) NOT NULL CONSTRAINT DF_FamilyParentInvites_Role DEFAULT N'parent',
    CreatedAtUtc datetime2 NOT NULL,
    ExpiresAtUtc datetime2 NOT NULL,
    AcceptedAtUtc datetime2 NULL,
    AcceptedUserId uniqueidentifier NULL,
    CONSTRAINT FK_FamilyParentInvites_Family FOREIGN KEY (FamilyId) REFERENCES dbo.Families (Id),
    CONSTRAINT FK_FamilyParentInvites_Inviter FOREIGN KEY (InvitedByUserId) REFERENCES dbo.Users (Id),
    CONSTRAINT FK_FamilyParentInvites_AcceptedUser FOREIGN KEY (AcceptedUserId) REFERENCES dbo.Users (Id),
    CONSTRAINT CK_FamilyParentInvites_Role CHECK (Role IN (N'parent', N'guardian')),
    CONSTRAINT UQ_FamilyParentInvites_TokenHash UNIQUE (TokenHash)
);

CREATE UNIQUE INDEX UX_FamilyParentInvites_PendingEmail
    ON dbo.FamilyParentInvites (Email)
    WHERE AcceptedAtUtc IS NULL;

CREATE INDEX IX_FamilyParentInvites_Family
    ON dbo.FamilyParentInvites (FamilyId, CreatedAtUtc);

CREATE TABLE dbo.TopicGenerationRuns (
    Id uniqueidentifier NOT NULL CONSTRAINT PK_TopicGenerationRuns PRIMARY KEY,
    AgeWindow nvarchar(20) NOT NULL,
    TargetCount int NOT NULL,
    CreatedCount int NOT NULL CONSTRAINT DF_TopicGen_Created DEFAULT 0,
    SkippedSimilar int NOT NULL CONSTRAINT DF_TopicGen_Skipped DEFAULT 0,
    Provider nvarchar(50) NOT NULL,
    Model nvarchar(100) NOT NULL,
    PromptTokens int NOT NULL CONSTRAINT DF_TopicGen_PromptTok DEFAULT 0,
    CompletionTokens int NOT NULL CONSTRAINT DF_TopicGen_CompTok DEFAULT 0,
    TotalTokens int NOT NULL CONSTRAINT DF_TopicGen_TotalTok DEFAULT 0,
    Status nvarchar(20) NOT NULL CONSTRAINT DF_TopicGen_Status DEFAULT N'running',
    ErrorMessage nvarchar(1000) NULL,
    CreatedAtUtc datetime2 NOT NULL,
    CompletedAtUtc datetime2 NULL,
    CONSTRAINT CK_TopicGen_Status CHECK (
        Status IN (N'running', N'completed', N'failed', N'cancelled')
    )
);
