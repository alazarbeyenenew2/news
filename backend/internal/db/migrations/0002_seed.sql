-- Default global settings and a small sample medicine catalog.

INSERT INTO settings (key, value) VALUES
    ('subscription', '{"monthly_price": 500, "currency": "ETB", "trial_days": 30, "grace_days": 3}'::jsonb),
    ('verification', '{"autohide_hours": 24, "min_reports": 2}'::jsonb)
ON CONFLICT (key) DO NOTHING;

-- A handful of common medicines (English + Amharic, brand + generic) so search
-- works out of the box. Extend via the admin catalog later.
INSERT INTO medicines (generic_name, generic_name_am, brand_name, brand_name_am, form, strength) VALUES
    ('Paracetamol', 'ፓራሲታሞል', 'Panadol', 'ፓናዶል', 'tablet', '500mg'),
    ('Paracetamol', 'ፓራሲታሞል', 'Tylenol', 'ታይለኖል', 'tablet', '500mg'),
    ('Amoxicillin', 'አሞክሲሲሊን', 'Amoxil', 'አሞክሲል', 'capsule', '500mg'),
    ('Ibuprofen', 'አይቡፕሮፌን', 'Brufen', 'ብሩፈን', 'tablet', '400mg'),
    ('Metformin', 'ሜትፎርሚን', 'Glucophage', 'ግሉኮፌጅ', 'tablet', '850mg'),
    ('Amlodipine', 'አምሎዲፒን', 'Norvasc', 'ኖርቫስክ', 'tablet', '5mg'),
    ('Omeprazole', 'ኦሜፕራዞል', 'Losec', 'ሎሴክ', 'capsule', '20mg'),
    ('Azithromycin', 'አዚትሮማይሲን', 'Zithromax', 'ዚትሮማክስ', 'tablet', '500mg'),
    ('Ciprofloxacin', 'ሲፕሮፍሎክሳሲን', 'Cipro', 'ሲፕሮ', 'tablet', '500mg'),
    ('Salbutamol', 'ሳልቡታሞል', 'Ventolin', 'ቬንቶሊን', 'inhaler', '100mcg')
ON CONFLICT DO NOTHING;
