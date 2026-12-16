-- One ink drawing per topic. pending until the API decides, skipped when the
-- real thing is already in the room, stored when a private blob holds the PNG.

ALTER TABLE dbo.Topics ADD InkDrawingStatus nvarchar(20) NOT NULL
    CONSTRAINT DF_Topics_InkDrawingStatus DEFAULT N'pending';

ALTER TABLE dbo.Topics ADD InkDrawingBlob nvarchar(300) NULL;

ALTER TABLE dbo.Topics ADD CONSTRAINT CK_Topics_InkDrawingStatus
    CHECK (InkDrawingStatus IN (N'pending', N'skipped', N'stored'));
