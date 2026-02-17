-- Fix duplicate skins - keep only the first one for each name
DELETE FROM skins a
USING skins b
WHERE a.id > b.id AND a.name = b.name;

-- Add unique constraint on name
ALTER TABLE skins ADD CONSTRAINT skins_name_unique UNIQUE (name);
