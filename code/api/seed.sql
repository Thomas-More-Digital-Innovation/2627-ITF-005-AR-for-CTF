-- Development data only: the tokens are public, so never load this at an event.
INSERT INTO booths (token, question, accepted_answers, flag, presentation)
VALUES
    ('dev-booth-1', 'Which port does HTTPS use by default?', '{443}', 'CTF{dev_https}', 'flag'),
    ('dev-booth-2', 'What does the "S" in SSH stand for?', '{secure}', 'CTF{dev_ssh}', 'flag'),
    ('dev-booth-3', 'Which attack tricks people into giving away their password by email?', '{phishing}', 'CTF{dev_phishing}', 'flag')
ON CONFLICT (token) DO UPDATE SET
    question = EXCLUDED.question,
    accepted_answers = EXCLUDED.accepted_answers,
    flag = EXCLUDED.flag,
    presentation = EXCLUDED.presentation,
    updated_at = now();
