-- Lesson rows are immutable revisions. A refresh inserts a new row.
-- A child keeps the revision they explored. New opens use the latest row.

DROP INDEX UX_TopicLessons_CacheKey ON dbo.TopicLessons;

CREATE INDEX IX_TopicLessons_Topic_Generated
    ON dbo.TopicLessons (TopicId, AgeBand, Locale, GeneratedAtUtc DESC);

ALTER TABLE dbo.ChildTopicEvents ADD LessonId uniqueidentifier NULL;

ALTER TABLE dbo.ChildTopicEvents
    ADD CONSTRAINT FK_ChildTopicEvents_Lesson FOREIGN KEY (LessonId) REFERENCES dbo.TopicLessons (Id);

ALTER TABLE dbo.ChildTopicEvents DROP CONSTRAINT CK_ChildTopicEvents_EventType;

ALTER TABLE dbo.ChildTopicEvents ADD CONSTRAINT CK_ChildTopicEvents_EventType CHECK (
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
        N'not_interested',
        N'content_off'
    )
);

CREATE INDEX IX_ChildTopicEvents_Lesson_ContentOff
    ON dbo.ChildTopicEvents (LessonId, EventType)
    WHERE LessonId IS NOT NULL AND EventType = N'content_off';
