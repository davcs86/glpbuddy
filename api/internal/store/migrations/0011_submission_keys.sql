ALTER TABLE doses ADD COLUMN submission_key TEXT;
CREATE UNIQUE INDEX doses_submission ON doses (user_id, submission_key) WHERE submission_key IS NOT NULL;
ALTER TABLE weights ADD COLUMN submission_key TEXT;
CREATE UNIQUE INDEX weights_submission ON weights (user_id, submission_key) WHERE submission_key IS NOT NULL;
-- The effects of one save share its key.
ALTER TABLE side_effects ADD COLUMN submission_key TEXT;
CREATE UNIQUE INDEX side_effects_submission ON side_effects (user_id, submission_key, coalesce(effect, type_id))
	WHERE submission_key IS NOT NULL;
ALTER TABLE intakes ADD COLUMN submission_key TEXT;
CREATE UNIQUE INDEX intakes_submission ON intakes (user_id, submission_key) WHERE submission_key IS NOT NULL;
