-- The first drawing check treated almost every topic as already in the room
-- and saved that skip. Put those topics back to pending so the next lesson
-- open can decide again. Stored drawings stay where they are.

UPDATE dbo.Topics
SET InkDrawingStatus = N'pending',
    InkDrawingBlob = NULL
WHERE InkDrawingStatus = N'skipped';
