-- Demo content for development: every hospital, doctor and claim here is
-- made up. cmd/seed runs it in one transaction on an empty catalog.

INSERT INTO cities (slug, name, state) VALUES
    ('delhi-ncr', 'Delhi NCR', 'Delhi'),
    ('mumbai', 'Mumbai', 'Maharashtra'),
    ('chennai', 'Chennai', 'Tamil Nadu'),
    ('bengaluru', 'Bengaluru', 'Karnataka'),
    ('kolkata', 'Kolkata', 'West Bengal'),
    ('hyderabad', 'Hyderabad', 'Telangana');

INSERT INTO accreditations (slug, name, full_name) VALUES
    ('jci', 'JCI', 'Joint Commission International'),
    ('nabh', 'NABH', 'National Accreditation Board for Hospitals & Healthcare Providers'),
    ('nabl', 'NABL', 'National Accreditation Board for Testing and Calibration Laboratories');

INSERT INTO specialties (slug, name, summary, body_html, seo_title, seo_description, published_at) VALUES
    ('cardiac-sciences', 'Cardiac Sciences',
     'Bypass surgery, valve repair and replacement, TAVI and heart care for children, at high-volume heart institutes.',
     '<p>India''s leading cardiac institutes perform large numbers of beating-heart bypass operations, minimally invasive valve surgery and catheter procedures such as TAVI, supported by dedicated cardiac intensive care.</p><h2>When to ask for a second opinion</h2><p>Before choosing between stents and bypass surgery, before valve repair or replacement, and before any heart surgery for a child.</p>',
     'Heart surgery and cardiac care in India', 'Compare accredited heart hospitals and senior cardiac surgeons in India, and get a free second opinion.', now()),
    ('oncology', 'Oncology and Cancer Care',
     'Cancer surgery, chemotherapy, radiotherapy and immunotherapy, planned by a tumour board of specialists.',
     '<p>Tumour boards bring surgical, medical and radiation oncologists together to plan organ-preserving surgery, targeted therapy and image-guided radiotherapy.</p><h2>When to ask for a second opinion</h2><p>After a biopsy confirms cancer, before major surgery, and when choosing between targeted therapy and transplant.</p>',
     'Cancer treatment in India', 'Find accredited cancer hospitals and senior oncologists in India and get your reports reviewed for free.', now()),
    ('orthopaedics', 'Orthopaedics and Joint Replacement',
     'Robotic knee and hip replacement, spine surgery and sports injuries, with physiotherapy from the first day.',
     '<p>Specialist orthopaedic centres combine robotic-arm joint alignment with enhanced-recovery physiotherapy, so most patients walk within a day of surgery.</p>',
     'Knee, hip and spine surgery in India', 'Robotic joint replacement and spine surgery at accredited Indian hospitals. Get a free treatment plan.', now()),
    ('neurosciences', 'Neurosciences',
     'Brain tumour surgery, deep brain stimulation, epilepsy surgery and stroke care.',
     '<p>Neurosurgery departments with intraoperative MRI and neuronavigation treat skull-base tumours, movement disorders and complex spine conditions.</p>',
     'Brain and spine surgery in India', 'Compare neurosurgeons and neurology centres at accredited hospitals in India.', now()),
    ('organ-transplant', 'Organ Transplant',
     'Living donor liver and kidney transplants under India''s legal and ethical donor approval process.',
     '<p>Accredited transplant centres in India carry out living donor liver and kidney transplants. Every transplant is approved by a government authorisation committee.</p>',
     'Liver and kidney transplant in India', 'Living donor liver and kidney transplant at accredited Indian hospitals. Free case review.', now()),
    ('gastroenterology', 'Gastroenterology',
     'Endoscopy, liver care and keyhole surgery for the stomach, bowel and pancreas.',
     '<p>Digestive disease institutes offer advanced endoscopy (ERCP and EUS), keyhole surgery and specialist liver clinics.</p>',
     'Gastroenterology and liver care in India', 'Endoscopy, liver care and GI surgery at accredited hospitals in India.', now()),
    ('fertility', 'Fertility and IVF',
     'IVF, ICSI and fertility preservation at clinics with modern embryology laboratories.',
     '<p>Fertility centres with modern embryology laboratories offer IVF, ICSI, genetic testing of embryos and individual stimulation plans.</p>',
     'IVF and fertility treatment in India', 'Ethical IVF and fertility care at accredited Indian clinics. Get a free opinion.', now()),
    ('urology', 'Urology and Nephrology',
     'Robotic prostate surgery, laser kidney stone removal and kidney care.',
     '<p>Robotic cancer surgery, incision-free laser treatment for kidney stones, reconstructive urology and care for chronic kidney disease.</p>',
     'Urology and kidney care in India', 'Robotic urology and kidney stone treatment at accredited hospitals in India.', now());

INSERT INTO treatments (specialty_id, slug, name, summary, body_html, seo_title, seo_description, published_at)
SELECT s.id, t.slug, t.name, t.summary, t.body_html, t.name || ' in India',
       'Compare hospitals and specialists for ' || lower(t.name) || ' in India and get a free treatment plan.', now()
FROM (VALUES
    ('cardiac-sciences', 'coronary-artery-bypass-graft', 'Coronary artery bypass surgery (CABG)',
     'Restores blood flow to the heart by bypassing blocked arteries with grafts.',
     '<p>Bypass surgery uses arteries or veins from elsewhere in the body to route blood around blocked coronary arteries.</p><h2>Who it is for</h2><p>People with blockages in several coronary arteries, or in the left main artery.</p><h2>Typical stay</h2><p>About a week in hospital, and four to six weeks of recovery.</p>'),
    ('cardiac-sciences', 'tavi', 'TAVI valve replacement',
     'Replaces a narrowed aortic valve through a catheter, without opening the chest.',
     '<p>A new valve is guided to the heart through an artery in the groin.</p><h2>Typical stay</h2><p>Three to four days in hospital, and one to two weeks of recovery.</p>'),
    ('orthopaedics', 'robotic-knee-replacement', 'Robotic knee replacement',
     'Replaces worn knee surfaces with implants placed with robotic precision.',
     '<p>A robotic arm helps the surgeon place the implant within a fraction of a millimetre of the plan.</p><h2>Typical stay</h2><p>Three to five days in hospital, and walking with support from the first day.</p>'),
    ('orthopaedics', 'minimally-invasive-spine-surgery', 'Minimally invasive spine surgery',
     'Treats slipped discs and spinal stenosis through very small incisions.',
     '<p>Surgeons work through narrow tubes, which disturbs less muscle and shortens recovery.</p>'),
    ('organ-transplant', 'living-donor-liver-transplant', 'Living donor liver transplant',
     'Replaces a failing liver with part of a healthy liver from a family donor.',
     '<p>Both the donor''s liver and the new liver grow back to full size within weeks.</p>'),
    ('neurosciences', 'brain-tumour-surgery', 'Brain tumour surgery',
     'Removes brain tumours while protecting the areas that control speech and movement.',
     '<p>Neuronavigation and intraoperative imaging help the surgeon remove as much of the tumour as is safe.</p>'),
    ('oncology', 'breast-cancer-surgery', 'Breast cancer surgery',
     'Removes the cancer with clear margins while keeping the breast''s shape where possible.',
     '<p>Breast-conserving surgery is usually combined with chemotherapy, radiotherapy or hormone therapy.</p>'),
    ('oncology', 'bone-marrow-transplant', 'Bone marrow transplant',
     'Replaces diseased bone marrow with healthy stem cells.',
     '<p>Used for leukaemia, lymphoma, myeloma, aplastic anaemia and thalassaemia major.</p>'),
    ('gastroenterology', 'laparoscopic-gi-surgery', 'Laparoscopic GI surgery',
     'Keyhole surgery for the gallbladder, bowel, oesophagus and pancreas.',
     '<p>Smaller cuts mean less pain and a shorter stay than open surgery.</p>'),
    ('fertility', 'ivf-icsi', 'IVF and ICSI',
     'Fertilisation in the laboratory, followed by transfer of the healthiest embryo.',
     '<p>A plan is made for each couple after tests on both partners.</p>'),
    ('urology', 'robotic-prostatectomy', 'Robotic prostatectomy',
     'Removes the prostate with a robot, protecting the nerves around it.',
     '<p>Used for prostate cancer that has not spread.</p>'),
    ('urology', 'laser-kidney-stone-removal', 'Laser kidney stone removal (RIRS)',
     'Breaks kidney stones into dust with a laser, without any incision.',
     '<p>A thin flexible scope reaches the stone through the urinary tract.</p>')
) AS t (specialty, slug, name, summary, body_html)
JOIN specialties s ON s.slug = t.specialty;

INSERT INTO hospitals (city_id, slug, name, summary, body_html, seo_title, seo_description, address,
                       established_year, bed_count, published_at)
SELECT c.id, h.slug, h.name, h.summary, '<p>' || h.summary || '</p>', h.name || ', ' || c.name,
       'Treatments, specialists and accreditations at ' || h.name || ', ' || c.name || '.',
       h.address, h.established, h.beds, now()
FROM (VALUES
    ('delhi-ncr', 'kalindi-multispecialty-institute', 'Kalindi Multispecialty Institute',
     'A quaternary care hospital known for heart surgery, liver transplants and a dedicated international patient lounge.',
     'Sector 44, Gurugram', 1996, 710),
    ('mumbai', 'konkan-quaternary-care-centre', 'Konkan Quaternary Care Centre',
     'Robotic surgery suites, multidisciplinary tumour boards and admission desks for patients from India and abroad.',
     'Parel, Mumbai', 2004, 550),
    ('chennai', 'coromandel-heart-and-transplant-hospital', 'Coromandel Heart and Transplant Hospital',
     'A South Indian referral centre for complex heart surgery, cancer care and multi-organ transplants.',
     'Greams Road, Chennai', 1988, 620),
    ('bengaluru', 'bengaluru-neuro-and-oncology-institute', 'Bengaluru Neuro and Oncology Institute',
     'Neurosurgery with intraoperative MRI, bone marrow transplant units and robotic joint replacement.',
     'Whitefield, Bengaluru', 2011, 480),
    ('kolkata', 'eastern-medical-foundation-hospital', 'Eastern Medical Foundation Hospital',
     'A trusted referral centre for families from eastern India and Bangladesh, with Bengali-speaking coordinators.',
     'EM Bypass, Kolkata', 1999, 450),
    ('hyderabad', 'deccan-advanced-specialty-hospital', 'Deccan Advanced Specialty Hospital',
     'Fertility laboratories, advanced endoscopy suites and robotic urology under one roof.',
     'Banjara Hills, Hyderabad', 2008, 520),
    ('delhi-ncr', 'yamuna-heart-and-cancer-centre', 'Yamuna Heart and Cancer Centre',
     'Integrated digestive disease care, precision radiotherapy and an international patient desk open every day.',
     'Saket, New Delhi', 2002, 640),
    ('mumbai', 'western-spine-and-urology-institute', 'Western Spine and Urology Institute',
     'A focused hospital for nerve-sparing robotic urology and endoscopic spine surgery.',
     'Andheri West, Mumbai', 2014, 410)
) AS h (city, slug, name, summary, address, established, beds)
JOIN cities c ON c.slug = h.city;

INSERT INTO hospital_accreditations (hospital_id, accreditation_id)
SELECT h.id, a.id
FROM (VALUES
    ('kalindi-multispecialty-institute', 'jci'), ('kalindi-multispecialty-institute', 'nabh'),
    ('konkan-quaternary-care-centre', 'jci'), ('konkan-quaternary-care-centre', 'nabh'),
    ('coromandel-heart-and-transplant-hospital', 'jci'), ('coromandel-heart-and-transplant-hospital', 'nabh'),
    ('bengaluru-neuro-and-oncology-institute', 'nabh'), ('bengaluru-neuro-and-oncology-institute', 'nabl'),
    ('eastern-medical-foundation-hospital', 'nabh'), ('eastern-medical-foundation-hospital', 'nabl'),
    ('deccan-advanced-specialty-hospital', 'jci'), ('deccan-advanced-specialty-hospital', 'nabh'),
    ('yamuna-heart-and-cancer-centre', 'jci'), ('yamuna-heart-and-cancer-centre', 'nabh'),
    ('western-spine-and-urology-institute', 'nabh'), ('western-spine-and-urology-institute', 'nabl')
) AS link (hospital, accreditation)
JOIN hospitals h ON h.slug = link.hospital
JOIN accreditations a ON a.slug = link.accreditation;

INSERT INTO hospital_treatments (hospital_id, treatment_id)
SELECT h.id, t.id
FROM (VALUES
    ('kalindi-multispecialty-institute', 'coronary-artery-bypass-graft'),
    ('kalindi-multispecialty-institute', 'tavi'),
    ('kalindi-multispecialty-institute', 'living-donor-liver-transplant'),
    ('konkan-quaternary-care-centre', 'living-donor-liver-transplant'),
    ('konkan-quaternary-care-centre', 'breast-cancer-surgery'),
    ('konkan-quaternary-care-centre', 'robotic-knee-replacement'),
    ('coromandel-heart-and-transplant-hospital', 'coronary-artery-bypass-graft'),
    ('coromandel-heart-and-transplant-hospital', 'breast-cancer-surgery'),
    ('bengaluru-neuro-and-oncology-institute', 'brain-tumour-surgery'),
    ('bengaluru-neuro-and-oncology-institute', 'bone-marrow-transplant'),
    ('bengaluru-neuro-and-oncology-institute', 'robotic-knee-replacement'),
    ('eastern-medical-foundation-hospital', 'robotic-knee-replacement'),
    ('eastern-medical-foundation-hospital', 'coronary-artery-bypass-graft'),
    ('eastern-medical-foundation-hospital', 'laparoscopic-gi-surgery'),
    ('deccan-advanced-specialty-hospital', 'ivf-icsi'),
    ('deccan-advanced-specialty-hospital', 'laparoscopic-gi-surgery'),
    ('deccan-advanced-specialty-hospital', 'laser-kidney-stone-removal'),
    ('yamuna-heart-and-cancer-centre', 'laparoscopic-gi-surgery'),
    ('yamuna-heart-and-cancer-centre', 'breast-cancer-surgery'),
    ('western-spine-and-urology-institute', 'robotic-prostatectomy'),
    ('western-spine-and-urology-institute', 'minimally-invasive-spine-surgery'),
    ('western-spine-and-urology-institute', 'laser-kidney-stone-removal')
) AS link (hospital, treatment)
JOIN hospitals h ON h.slug = link.hospital
JOIN treatments t ON t.slug = link.treatment;

INSERT INTO doctors (specialty_id, slug, name, summary, body_html, seo_title, seo_description, job_title,
                     qualifications, languages, practising_since, registration_number, published_at)
SELECT s.id, d.slug, d.name, d.summary, '<p>' || d.summary || '</p>', d.name || ', ' || d.job_title,
       d.name || ' is a ' || lower(s.name) || ' specialist. Ask Cura Sathi for a free opinion.',
       d.job_title, d.qualifications, d.languages, d.since, 'DEMO-' || upper(left(md5(d.slug), 8)), now()
FROM (VALUES
    ('cardiac-sciences', 'dr-arvind-deshmukh', 'Dr Arvind Deshmukh',
     'Leads the adult heart surgery team, with a focus on beating-heart bypass and valve repair.',
     'Head of Adult Cardiac Surgery', 'MBBS, MS, MCh (CTVS)', ARRAY['English', 'Hindi', 'Marathi'], 1999),
    ('oncology', 'dr-meenakshi-sundaram', 'Dr Meenakshi Sundaram',
     'Chairs the tumour board, specialising in targeted therapy and immunotherapy for breast and GI cancers.',
     'Director of Medical Oncology', 'MBBS, MD, DM (Medical Oncology)', ARRAY['English', 'Tamil', 'Hindi'], 2004),
    ('orthopaedics', 'dr-siddharth-banerjee', 'Dr Siddharth Banerjee',
     'Introduced robotic knee and hip replacement to the hospital, and treats many patients from Bangladesh.',
     'Lead Joint Replacement Surgeon', 'MBBS, MS (Ortho), FRCS', ARRAY['English', 'Bengali', 'Hindi'], 2006),
    ('neurosciences', 'dr-kavita-rao', 'Dr Kavita Rao',
     'Specialises in brain tumour microsurgery, awake craniotomy and endoscopic spine surgery.',
     'Senior Consultant Neurosurgeon', 'MBBS, MCh (Neurosurgery)', ARRAY['English', 'Kannada', 'Hindi', 'Telugu'], 2007),
    ('organ-transplant', 'dr-rajeshwar-kulkarni', 'Dr Rajeshwar Kulkarni',
     'Leads the living donor liver transplant programme, with a strong focus on donor safety.',
     'Chief of Liver Transplant Surgery', 'MBBS, MS, MCh (HPB and Transplant)', ARRAY['English', 'Hindi', 'Marathi'], 2002),
    ('fertility', 'dr-anjali-menon', 'Dr Anjali Menon',
     'Known for ethical, evidence-based fertility care and mild-stimulation IVF.',
     'Clinical Director, Fertility', 'MBBS, MS (OBG), Fellowship in IVF', ARRAY['English', 'Malayalam', 'Telugu', 'Hindi'], 2008),
    ('gastroenterology', 'dr-vikram-nair', 'Dr Vikram Nair',
     'An interventional endoscopist specialising in ERCP, endoscopic ultrasound and pancreatic disease.',
     'Director of Endoscopy and Hepatology', 'MBBS, MD, DM (Gastroenterology)', ARRAY['English', 'Hindi', 'Malayalam'], 2003),
    ('urology', 'dr-pranav-joshi', 'Dr Pranav Joshi',
     'Specialises in nerve-sparing robotic prostate surgery and laser treatment for kidney stones.',
     'Head of Robotic Urology', 'MBBS, MS, MCh (Urology)', ARRAY['English', 'Hindi', 'Gujarati', 'Marathi'], 2005)
) AS d (specialty, slug, name, summary, job_title, qualifications, languages, since)
JOIN specialties s ON s.slug = d.specialty;

INSERT INTO doctor_hospitals (doctor_id, hospital_id)
SELECT d.id, h.id
FROM (VALUES
    ('dr-arvind-deshmukh', 'kalindi-multispecialty-institute'),
    ('dr-meenakshi-sundaram', 'coromandel-heart-and-transplant-hospital'),
    ('dr-siddharth-banerjee', 'eastern-medical-foundation-hospital'),
    ('dr-kavita-rao', 'bengaluru-neuro-and-oncology-institute'),
    ('dr-rajeshwar-kulkarni', 'konkan-quaternary-care-centre'),
    ('dr-anjali-menon', 'deccan-advanced-specialty-hospital'),
    ('dr-vikram-nair', 'yamuna-heart-and-cancer-centre'),
    ('dr-pranav-joshi', 'western-spine-and-urology-institute')
) AS link (doctor, hospital)
JOIN doctors d ON d.slug = link.doctor
JOIN hospitals h ON h.slug = link.hospital;

INSERT INTO doctor_treatments (doctor_id, treatment_id)
SELECT d.id, t.id
FROM (VALUES
    ('dr-arvind-deshmukh', 'coronary-artery-bypass-graft'),
    ('dr-arvind-deshmukh', 'tavi'),
    ('dr-meenakshi-sundaram', 'breast-cancer-surgery'),
    ('dr-siddharth-banerjee', 'robotic-knee-replacement'),
    ('dr-kavita-rao', 'brain-tumour-surgery'),
    ('dr-kavita-rao', 'minimally-invasive-spine-surgery'),
    ('dr-rajeshwar-kulkarni', 'living-donor-liver-transplant'),
    ('dr-anjali-menon', 'ivf-icsi'),
    ('dr-vikram-nair', 'laparoscopic-gi-surgery'),
    ('dr-pranav-joshi', 'robotic-prostatectomy'),
    ('dr-pranav-joshi', 'laser-kidney-stone-removal')
) AS link (doctor, treatment)
JOIN doctors d ON d.slug = link.doctor
JOIN treatments t ON t.slug = link.treatment;

INSERT INTO articles (slug, name, summary, body_html, seo_title, seo_description, reviewer_id, reviewed_on, published_at)
SELECT a.slug, a.name, a.summary, a.body_html, a.name, a.summary, d.id, CASE WHEN d.id IS NULL THEN NULL ELSE current_date END,
       now() - a.age
FROM (VALUES
    ('indian-medical-visa-guide', 'How to apply for an Indian medical visa',
     'The documents you need, how hospital invitation letters work, and who can travel with you.',
     '<h2>Medical visa or e-medical visa</h2><p>Most patients can apply online for an e-medical visa. Some nationalities apply at an Indian mission instead.</p><h2>The hospital''s invitation letter</h2><p>Once you choose a hospital, it issues a letter that supports your application.</p><h2>Travelling with family</h2><p>Up to two attendants can travel with the patient on medical attendant visas.</p>',
     NULL, interval '2 days'),
    ('choosing-an-accredited-hospital', 'How to choose an accredited hospital in India',
     'What JCI and NABH accreditation mean, and why a specialist''s experience matters as much.',
     '<h2>Why accreditation matters</h2><p>Independent accreditation checks infection control, nursing care and patient safety.</p><h2>JCI and NABH</h2><p>JCI is international; NABH is India''s national standard.</p>',
     'dr-arvind-deshmukh', interval '9 days'),
    ('getting-a-second-opinion', 'When to get a second opinion before surgery',
     'A second opinion can confirm a diagnosis or suggest a gentler treatment. Here is when to ask for one.',
     '<h2>Before major surgery</h2><p>Ask for a second opinion before any operation that cannot be undone.</p><h2>What to send</h2><p>Recent reports, scans and a list of your medicines.</p>',
     'dr-meenakshi-sundaram', interval '16 days')
) AS a (slug, name, summary, body_html, reviewer, age)
LEFT JOIN doctors d ON d.slug = a.reviewer;

INSERT INTO faqs (question, answer_html, position, published_at) VALUES
    ('Does Cura Sathi charge patients a fee?',
     '<p>No. Reviewing your reports, shortlisting specialists and coordinating your visit are free for patients.</p>', 1, now()),
    ('Do I pay Cura Sathi for my treatment?',
     '<p>No. You pay the hospital directly. We never collect money for treatment.</p>', 2, now()),
    ('Why are treatment prices not shown on the website?',
     '<p>Every case is different. The hospital gives you a written estimate once a specialist has reviewed your reports.</p>', 3, now()),
    ('How quickly will I hear back?',
     '<p>A coordinator usually contacts you within one working day. Specialist opinions follow once your reports are reviewed.</p>', 4, now()),
    ('Can you help with a medical visa?',
     '<p>Yes. We ask the hospital for a visa invitation letter and explain each step of the application.</p>', 5, now()),
    ('How are my medical reports kept private?',
     '<p>Reports are stored privately and shared only with the specialists reviewing your case. You can ask us to erase them at any time.</p>', 6, now());
