-- Payment time chosen in the "send requisites" prompt (0 = shop default).
ALTER TABLE pending_inputs ADD COLUMN payment_minutes INT NOT NULL DEFAULT 0;
