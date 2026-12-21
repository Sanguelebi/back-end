package database

import (
	"fmt"
	"log"

	"course-selection-platform/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedDatabase checks if the database is empty. If no users exist,
// it wipes dependent tables and populates the initial seed dataset inside a transaction.
func SeedDatabase(db *gorm.DB) error {
	var count int64

	// Check if the users table exists and already contains seeded data
	if db.Migrator().HasTable(&models.Users{}) {
		if err := db.Model(&models.Users{}).Count(&count).Error; err != nil {
			return err
		}

		if count > 0 {
			log.Println("[INFO] Database already contains data. Skipping seed execution.")
			return nil
		}
	}

	log.Println("[INFO] Database is empty. Starting transactional database seeding...")

	// Execute all wipe and seed operations inside a DB transaction
	return db.Transaction(func(tx *gorm.DB) error {
		// ======== 0. Wipe All Existing Data ========
		tables, err := tx.Migrator().GetTables()
		if err != nil {
			return err
		}

		for _, table := range tables {
			if err := tx.Migrator().DropTable(table); err != nil {
				return err
			}
		}

		if err := tx.AutoMigrate(
			&models.Faculty{},
			&models.Course{},
			&models.Users{},
			&models.CoordinatorCourse{},
			&models.Subject{},
			&models.SubjectPrerequisite{},
			&models.ChoosableSubjects{},
			&models.Lecturer{},
			&models.SubjectGroup{},
			&models.SubjectGroupSession{},
			&models.StudentPriorityList{},
			&models.EnrollmentTable{},
			&models.LecturerRating{},
			&models.SubjectRecommendation{},
			&models.SubjectDifficulty{},
			&models.ActiveRegistration{},
			&models.InactiveRegistration{},
			&models.StudentSubjectAllowance{},
		); err != nil {
			return err
		}

		log.Println("[INFO] Database dropped and re-migrated cleanly.")

		// ======== 1. Seed Faculties (2 SANGU Schools) ========
		faculties := []models.Faculty{
			{
				Name:        "ბიზნესის, კომპიუტინგისა და სოციალურ მეცნიერებათა სკოლა",
				Description: "კომპიუტერული მეცნიერების, ინფორმაციული ტექნოლოგიების, ბიზნესის ადმინისტრირებისა და ფსიქოლოგიის სკოლა",
			},
			{
				Name:        "ჰუმანიტარულ მეცნიერებათა და სამართლის სკოლა",
				Description: "სამართლის, საერთაშორისო ურთიერთობების, სოციალურ-პოლიტიკურ და ჰუმანიტარულ მეცნიერებათა სკოლა",
			},
		}
		for i := range faculties {
			if err := tx.FirstOrCreate(&faculties[i], models.Faculty{Name: faculties[i].Name}).Error; err != nil {
				return err
			}
		}

		// ======== 1.5. Seed Courses (4 Courses across 2 Schools) ========
		courses := []models.Course{
			{
				Name:        "კომპიუტერული მეცნიერება და IT",
				Description: "კომპიუტერული მეცნიერების, პროგრამული ინჟინერიისა და ინფორმაციული ტექნოლოგიების საბაკალავრო პროგრამა",
				FacultyID:   faculties[0].ID,
			},
			{
				Name:        "ბიზნესის ადმინისტრირება",
				Description: "ეკონომიკის, მენეჯმენტის, ფინანსებისა და მარკეტინგის საბაკალავრო პროგრამა",
				FacultyID:   faculties[0].ID,
			},
			{
				Name:        "სამართალი",
				Description: "საჯარო, კერძო, სისხლისა და საერთაშორისო სამართლის საბაკალავრო პროგრამა",
				FacultyID:   faculties[1].ID,
			},
			{
				Name:        "სოციალური და პოლიტიკური მეცნიერებები",
				Description: "საერთაშორისო ურთიერთობების, ფსიქოლოგიის, ჟურნალისტიკისა და სოციოლოგიის საბაკალავრო პროგრამა",
				FacultyID:   faculties[1].ID,
			},
		}
		courseByName := make(map[string]models.Course, len(courses))
		for i := range courses {
			if err := tx.FirstOrCreate(&courses[i], models.Course{
				FacultyID: courses[i].FacultyID,
				Name:      courses[i].Name,
			}).Error; err != nil {
				return err
			}
			courseByName[courses[i].Name] = courses[i]
		}

		// ======== 2. Seed Users ========
		activeStudentStatus := models.Active

		// Course IDs for Students and Managers
		csCourseID := &courses[0].ID
		businessCourseID := &courses[1].ID
		lawCourseID := &courses[2].ID
		socialCourseID := &courses[3].ID

		userSeeds := []struct {
			user          models.Users
			plainPassword string
		}{
			{
				user: models.Users{
					Email:         "admin@university.edu",
					Role:          models.RoleAdmin,
					FirstName:     "სისტემური",
					LastName:      "ადმინისტრატორი",
					Gender:        models.Male,
					PersonalNo:    "01001001001",
					PhoneNumber:   "+995555123456",
					PhotoUrl:      "https://example.com/admin.jpg",
					StudentStatus: nil,
					CourseID:      nil,
				},
				plainPassword: "AdminSecret123!",
			},
			{
				user: models.Users{
					Email:         "g.beridze@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "გიორგი",
					LastName:      "ბერიძე",
					Gender:        models.Male,
					PersonalNo:    "01001001002",
					PhoneNumber:   "+995555654321",
					PhotoUrl:      "https://example.com/student1.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      csCourseID, // users[1] - CS
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "n.kapanadze@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "ნინო",
					LastName:      "კაპანაძე",
					Gender:        models.Female,
					PersonalNo:    "01001001003",
					PhoneNumber:   "+995555987654",
					PhotoUrl:      "https://example.com/student2.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      lawCourseID, // users[2] - Law
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "d.maisuradze@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "დავით",
					LastName:      "მაისურაძე",
					Gender:        models.Male,
					PersonalNo:    "01001001004",
					PhoneNumber:   "+995555112233",
					PhotoUrl:      "https://example.com/student3.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      businessCourseID, // users[3] - Business
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "m.gelashvili@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "მარიამ",
					LastName:      "გელაშვილი",
					Gender:        models.Female,
					PersonalNo:    "01001001005",
					PhoneNumber:   "+995555334455",
					PhotoUrl:      "https://example.com/student4.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      businessCourseID, // users[4] - Business
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "l.gogichaishvili@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "ლუკა",
					LastName:      "გოგიჩაიშვილი",
					Gender:        models.Male,
					PersonalNo:    "01001001006",
					PhoneNumber:   "+995555667788",
					PhotoUrl:      "https://example.com/student5.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      socialCourseID, // users[5] - Social Sciences
				},
				plainPassword: "StudentPass123!",
			},
			// --- Managers (Program Heads) for testing GetSubjectStudentOverviewService ---
			{
				user: models.Users{
					Email:         "cs.manager@university.edu",
					Role:          models.RoleManager,
					FirstName:     "თამარ",
					LastName:      "აბაშიძე",
					Gender:        models.Female,
					PersonalNo:    "01001001007",
					PhoneNumber:   "+995555778899",
					PhotoUrl:      "https://example.com/manager_cs.jpg",
					StudentStatus: nil,
					CourseID:      csCourseID, // users[6] - CS Manager
				},
				plainPassword: "ManagerPass123!",
			},
			{
				user: models.Users{
					Email:         "bus.manager@university.edu",
					Role:          models.RoleManager,
					FirstName:     "ირაკლი",
					LastName:      "ჯავახიშვილი",
					Gender:        models.Male,
					PersonalNo:    "01001001008",
					PhoneNumber:   "+995555889900",
					PhotoUrl:      "https://example.com/manager_bus.jpg",
					StudentStatus: nil,
					CourseID:      businessCourseID, // users[7] - Business Manager
				},
				plainPassword: "ManagerPass123!",
			},
			{
				user: models.Users{
					Email:         "unassigned.manager@university.edu",
					Role:          models.RoleManager,
					FirstName:     "ნატო",
					LastName:      "მელიქიშვილი",
					Gender:        models.Female,
					PersonalNo:    "01001001009",
					PhoneNumber:   "+995555990011",
					PhotoUrl:      "https://example.com/manager_none.jpg",
					StudentStatus: nil,
					CourseID:      nil, // users[8] - Unassigned Manager (tests 400 error)
				},
				plainPassword: "ManagerPass123!",
			},
			// --- Additional CS Students to populate SubjectGroups ---
			{
				user: models.Users{
					Email:         "a.tsiklauri@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "ალექსანდრე",
					LastName:      "წიკლაური",
					Gender:        models.Male,
					PersonalNo:    "01001001010",
					PhoneNumber:   "+995555101010",
					PhotoUrl:      "https://example.com/student6.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      csCourseID, // users[9] - CS
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "t.khutsishvili@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "თეკლა",
					LastName:      "ხუციშვილი",
					Gender:        models.Female,
					PersonalNo:    "01001001011",
					PhoneNumber:   "+995555111111",
					PhotoUrl:      "https://example.com/student7.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      csCourseID, // users[10] - CS
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "s.lomidze@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "საბა",
					LastName:      "ლომიძე",
					Gender:        models.Male,
					PersonalNo:    "01001001012",
					PhoneNumber:   "+995555121212",
					PhotoUrl:      "https://example.com/student8.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      csCourseID, // users[11] - CS
				},
				plainPassword: "StudentPass123!",
			},
			{
				user: models.Users{
					Email:         "e.kvaratskhelia@university.edu",
					Role:          models.RoleStudent,
					FirstName:     "ელენე",
					LastName:      "კვარაცხელია",
					Gender:        models.Female,
					PersonalNo:    "01001001013",
					PhoneNumber:   "+995555131313",
					PhotoUrl:      "https://example.com/student9.jpg",
					StudentStatus: &activeStudentStatus,
					CourseID:      csCourseID, // users[12] - CS
				},
				plainPassword: "StudentPass123!",
			},
			// --- Coordinators (assigned to courses via CoordinatorCourse below) ---
			{
				user: models.Users{
					Email:         "cs.coordinator@university.edu",
					Role:          models.RoleCordinator,
					FirstName:     "ანა",
					LastName:      "ბაქრაძე",
					Gender:        models.Female,
					PersonalNo:    "01001001014",
					PhoneNumber:   "+995555141414",
					PhotoUrl:      "https://example.com/coordinator_cs.jpg",
					StudentStatus: nil,
					CourseID:      nil, // users[13] - CS & Business Coordinator
				},
				plainPassword: "CoordinatorPass123!",
			},
			{
				user: models.Users{
					Email:         "bus.coordinator@university.edu",
					Role:          models.RoleCordinator,
					FirstName:     "ნიკოლოზ",
					LastName:      "ჩიქოვანი",
					Gender:        models.Male,
					PersonalNo:    "01001001015",
					PhoneNumber:   "+995555151515",
					PhotoUrl:      "https://example.com/coordinator_bus.jpg",
					StudentStatus: nil,
					CourseID:      nil, // users[14] - Business & Social Sciences Coordinator
				},
				plainPassword: "CoordinatorPass123!",
			},
		}

		var users []models.Users
		userByEmail := make(map[string]models.Users, len(userSeeds))
		for _, seed := range userSeeds {
			hashedBytes, err := bcrypt.GenerateFromPassword([]byte(seed.plainPassword), bcrypt.DefaultCost)
			if err != nil {
				return err
			}

			u := seed.user
			u.Password = string(hashedBytes)

			if err := tx.FirstOrCreate(&u, models.Users{Email: u.Email}).Error; err != nil {
				return err
			}
			users = append(users, u)
			userByEmail[u.Email] = u
		}

		// ======== 2.5. Seed CoordinatorCourse Assignments ========
		coordinatorCourseSeeds := []struct {
			userEmail  string
			courseName string
		}{
			{"cs.coordinator@university.edu", "კომპიუტერული მეცნიერება და IT"},
			{"cs.coordinator@university.edu", "ბიზნესის ადმინისტრირება"},
			{"bus.coordinator@university.edu", "ბიზნესის ადმინისტრირება"},
			{"bus.coordinator@university.edu", "სოციალური და პოლიტიკური მეცნიერებები"},
		}
		for _, row := range coordinatorCourseSeeds {
			u, okUser := userByEmail[row.userEmail]
			if !okUser {
				return fmt.Errorf("unknown coordinator email %q", row.userEmail)
			}
			c, okCourse := courseByName[row.courseName]
			if !okCourse {
				return fmt.Errorf("unknown course name %q", row.courseName)
			}
			cc := models.CoordinatorCourse{UserID: u.ID, CourseID: c.ID}
			if err := tx.FirstOrCreate(&cc, cc).Error; err != nil {
				return err
			}
		}

		// ======== 3. Seed Subjects (20 per Course = 80 Total, exact UUIDs from subjects.csv) ========
		type subjectSeed struct {
			subjectUUID string
			name        string
			description string
			credit      int32
			courseIdx   int
		}

		rawSubjects := []subjectSeed{
			// --- Course 0: Computer Science & IT (20 subjects) ---
			{"5336230b-3fab-51b9-afa4-3855614a2247", "შესავალი პროგრამირებაში (Python)", "ალგორითმული აზროვნებისა და პროგრამირების საფუძვლები", 6, 0},
			{"54d99799-5957-56f6-8407-0aac1326bbab", "ობიექტზე ორიენტირებული პროგრამირება (Java)", "კლასები, მემკვიდრეობითობა, პოლიმორფიზმი და დიზაინ პატერნები", 6, 0},
			{"a3780c5a-b765-5d05-ba85-53211c509c01", "მონაცემთა სტრუქტურები და ალგორითმები", "ხეები, გრაფები, სორტირება და ალგორითმული სირთულის ანალიზი", 6, 0},
			{"d9fbcf36-7699-5559-b661-ac2a92a0909b", "მონაცემთა ბაზების სისტემები (SQL)", "რელაციური მონაცემთა ბაზები, ნორმალიზაცია და SQL მოთხოვნები", 5, 0},
			{"dd8eea2b-76b8-5bcd-8f3c-e154866ef04c", "ვებ-პროგრამირება (Frontend - React)", "თანამედროვე მომხმარებლის ინტერფეისების შექმნა React-ით", 5, 0},
			{"a24cb17c-0a90-5779-ac78-9d01f06d9629", "ვებ-პროგრამირება (Backend - Go)", "RESTful API-ებისა და მიკროსერვისების აგება Go-ზე", 6, 0},
			{"537f1991-212e-5182-bac0-f9cc1f582ee8", "კომპიუტერული ქსელები", "OSI მოდელი, TCP/IP პროტოკოლები, როუტინგი და ქსელური არქიტექტურა", 5, 0},
			{"fea83554-cf1d-5b93-87d9-3518613680b5", "ოპერაციული სისტემები (Linux)", "პროცესები, ნაკადები, მეხსიერების მართვა და ფაილური სისტემები", 5, 0},
			{"79090006-92bc-5116-9d99-4f9c957dcd27", "პროგრამული უზრუნველყოფის ინჟინერია", "Agile, Scrum, ტესტირება და სისტემების პროექტირება", 5, 0},
			{"6884273a-37fa-5810-bc8f-cf4f5518f736", "კიბერუსაფრთხოების საფუძვლები", "ქსელური შეტევების პრევენცია, ავთენტიფიკაცია და უსაფრთხოების აუდიტი", 5, 0},
			{"48be17b7-f643-5d61-a63a-6f364a03af0f", "ხელოვნური ინტელექტი", "ძიების ალგორითმები, ევრისტიკა და ინტელექტუალური აგენტები", 6, 0},
			{"9f9cdc3c-895a-518f-bdc0-0c800e79aa21", "მანქანური სწავლება (Machine Learning)", "რეგრესია, კლასიფიკაცია, კლასტერიზაცია და ნეირონული ქსელები", 6, 0},
			{"34e1261a-f578-59e9-9be4-5693341a44d0", "ღრუბლოვანი ტექნოლოგიები (AWS & Docker)", "კონტეინერიზაცია, ორკესტრაცია და ღრუბლოვანი ინფრასტრუქტურა", 5, 0},
			{"463ed943-357d-5a36-b001-552e8249f604", "მობილური აპლიკაციების დეველოპმენტი", "კროს-პლატფორმული მობილური აპლიკაციების შემუშავება", 5, 0},
			{"e0b20220-46dd-57af-aefa-554723b079fd", "კომპიუტერული არქიტექტურა", "პროცესორის მუშაობის პრინციპები, ასემბლერი და ციფრული ლოგიკა", 5, 0},
			{"c9e06035-2d5a-53bd-bf25-9537a61f2e34", "დისკრეტული მათემატიკა", "ლოგიკა, სიმრავლეთა თეორია, კომბინატორიკა და გრაფთა თეორია", 6, 0},
			{"a6a936a1-dfe8-5efc-82e1-07597e907011", "კალკულუსი I (მათემატიკური ანალიზი)", "ზღვრები, წარმოებულები და ინტეგრალები ინჟინერიისთვის", 6, 0},
			{"e0e29775-d85a-5437-bee9-dc95a7facd85", "წრფივი ალგებრა", "მატრიცები, ვექტორული სივრცეები და საკუთარი მნიშვნელობები", 5, 0},
			{"fc2bae2a-b74c-5561-8161-1e48273fb685", "განაწილებული სისტემები", "კონსენსუსის ალგორითმები, რეპლიკაცია და მაღალი ხელმისაწვდომობა", 6, 0},
			{"fc8859bb-b3e0-50d9-b922-afadb34e0bd5", "ადამიანისა და კომპიუტერის ურთიერთქმედება (UI/UX)", "მომხმარებლის გამოცდილების კვლევა და პროტოტიპირება", 4, 0},

			// --- Course 1: Business Administration (20 subjects) ---
			{"568b16c9-03fa-505e-bcb4-e64abcc6da89", "მიკროეკონომიკის პრინციპები", "მოთხოვნა-მიწოდება, ელასტიურობა და ბაზრის სტრუქტურები", 5, 1},
			{"75aa486b-4c2b-5eeb-9c37-3033f3f6c0b0", "მაკროეკონომიკის პრინციპები", "მშპ, ინფლაცია, უმუშევრობა და მონეტარული პოლიტიკა", 5, 1},
			{"158bd8cf-8786-57c8-a869-e59506a588db", "ფინანსური აღრიცხვა I", "ბუღალტრული ბალანსი, მოგება-ზარალის უწყისი და ფულადი ნაკადები", 6, 1},
			{"050c6168-3e9f-5442-a22b-4a670ccd8643", "მენეჯერული აღრიცხვა", "ხარჯების კალკულაცია, ბიუჯეტირება და შიდა კონტროლი", 5, 1},
			{"d69c73d3-a747-5539-ac6d-b7a3cbe8614f", "მენეჯმენტის საფუძვლები", "დაგეგმვა, ორგანიზება, ლიდერობა და კონტროლი ორგანიზაციებში", 5, 1},
			{"904cefc2-fa88-5c59-a7f2-7fb79134401e", "მარკეტინგის საფუძვლები", "ბაზრის სეგმენტაცია, პოზიციონირება და 4P მარკეტინგული მიქსი", 5, 1},
			{"33a015e6-7b2b-5158-b501-a1c33ded3850", "კორპორაციული ფინანსები", "კაპიტალის სტრუქტურა, ფულის დროითი ღირებულება და ინვესტიციები", 6, 1},
			{"d8333ddb-dbfb-5afc-bb36-4add3d8c67a5", "ადამიანური რესურსების მართვა (HRM)", "რეკრუტინგი, შეფასების სისტემები და მოტივაციის მექანიზმები", 5, 1},
			{"6a9ef54c-7033-52df-9d26-f5112abfbff5", "ოპერაციული მენეჯმენტი", "მიწოდების ჯაჭვი, მარაგების მართვა და ხარისხის კონტროლი", 5, 1},
			{"7ca6c5c9-5ae9-5ebf-866f-c13513954dfb", "ბიზნეს სტატისტიკა", "ალბათობის თეორია, ჰიპოთეზების ტესტირება და რეგრესიული ანალიზი", 5, 1},
			{"203b024f-31d6-55f4-90ca-383aba4191d2", "სტრატეგიული მენეჯმენტი", "კონკურენტული უპირატესობის მოპოვება და გრძელვადიანი დაგეგმვა", 6, 1},
			{"fc38219a-766c-5c12-aded-e219ed9928a2", "ციფრული მარკეტინგი", "SEO, SEM, სოციალური მედიის მართვა და ანალიტიკა", 5, 1},
			{"af69686e-b25d-5975-b278-b3379b55628b", "საერთაშორისო ბიზნესი", "გლობალური ბაზრები, ექსპორტ-იმპორტი და კულტურული გარემო", 5, 1},
			{"a6a10949-d6e7-5397-a2c4-42cb3c7e8257", "მეწარმეობა და სტარტაპების მართვა", "ბიზნეს მოდელის შექმნა, MVP და ვენჩურული კაპიტალი", 5, 1},
			{"02f0e7e0-fb2e-59a1-8247-d8b726803e28", "ორგანიზაციული ქცევა", "ჯგუფური დინამიკა, კონფლიქტების მართვა და ორგანიზაციული კულტურა", 4, 1},
			{"e856cd31-d37e-5213-bd20-c369d29827fe", "ბიზნეს ეთიკა და კორპორაციული პასუხისმგებლობა", "ეთიკური დილემები ბიზნესში და მდგრადი განვითარება", 4, 1},
			{"28055879-e5b0-5208-bd66-63b79ae15132", "საბანკო საქმე და ფინანსური ბაზრები", "კომერციული ბანკების ოპერაციები, ფასიანი ქაღალდები და რისკები", 5, 1},
			{"8e3ecb05-fec1-56e9-a32a-c8d02a18efd1", "საგადასახადო საქმე", "საქართველოს საგადასახადო კოდექსი და კომპანიების დაბეგვრა", 5, 1},
			{"9d8413ae-458b-571c-ac15-f32ceb4a0a4b", "პროექტების მართვა", "პროექტის სასიცოცხლო ციკლი, რისკები და რესურსების განაწილება", 5, 1},
			{"8d678bfb-d6da-5cde-83ca-e40f4ee2ec80", "ბიზნეს კომუნიკაციები და მოლაპარაკებები", "პრეზენტაციის უნარები, საქმიანი მიმოწერა და მოლაპარაკების ტექნიკა", 4, 1},

			// --- Course 2: Law (20 subjects) ---
			{"01d0b54d-5b1c-511a-8c84-0f67dbcc6ff9", "შესავალი სამართალმცოდნეობაში", "სამართლის არსი, წყაროები, სისტემა და ნორმის სტრუქტურა", 6, 2},
			{"66561082-4cfc-525e-8f3d-1c1eeab3e9fa", "საქართველოს კონსტიტუციური სამართალი", "სახელმწიფო მოწყობა, ხელისუფლების დანაწილება და კონსტიტუციური კონტროლი", 6, 2},
			{"d3ec9881-2e94-582b-b205-bea88e67882b", "სამოქალაქო სამართლის ზოგადი ნაწილი", "პირები, გარიგებები, ვადები და წარმომადგენლობა", 6, 2},
			{"7f64f5a1-31d9-5922-82bb-b2516efb94b1", "სანივთო სამართალი", "საკუთრება, მფლობელობა, იპოთეკა, გირავნობა და სერვიტუტი", 5, 2},
			{"56d99ae6-98da-5238-a025-6e661f852174", "ვალდებულებითი სამართალი (ზოგადი ნაწილი)", "ვალდებულების წარმოშობა, შესრულება, დარღვევა და შეწყვეტა", 6, 2},
			{"29704bc1-6e72-5e7b-9e4f-a850816bcbe7", "სახელშეკრულებო სამართალი", "ნასყიდობა, ქირავნობა, იჯარა, ნარდობა და სესხის ხელშეკრულებები", 6, 2},
			{"e840708f-dc7d-535b-a8fd-8d742a41f8c5", "სისხლის სამართლის ზოგადი ნაწილი", "დანაშაულის შემადგენლობა, მართლწინააღმდეგობა, ბრალი და სასჯელი", 6, 2},
			{"b845546c-0ca4-540e-93e8-05d773e0008a", "სისხლის სამართლის კერძო ნაწილი", "დანაშაულები სიცოცხლის, საკუთრებისა და სახელმწიფოს წინააღმდეგ", 6, 2},
			{"9c16a60c-e62a-5980-a44f-4812e1ba70c7", "ზოგადი ადმინისტრაციული სამართალი", "ადმინისტრაციული ორგანოები, ინდივიდუალური აქტები და ადმინისტრაციული წარმოება", 6, 2},
			{"5fbc0d02-4f5c-52bd-a142-c2cf919e07a7", "საერთაშორისო საჯარო სამართალი", "საერთაშორისო ხელშეკრულებები, სახელმწიფოთა პასუხისმგებლობა და გაერო", 5, 2},
			{"9c059376-e713-52f1-94b7-7b6ea9bd14f8", "სამოქალაქო საპროცესო სამართალი", "სარჩელი, მტკიცებულებები, სასამართლო განხილვა და გასაჩივრება", 6, 2},
			{"3b5a0976-7176-5beb-a20d-8a4dfad24fea", "სისხლის საპროცესო სამართალი", "გამოძიება, აღკვეთის ღონისძიებები, ნაფიც მსაჯულთა სასამართლო", 6, 2},
			{"855dba2f-8a5d-53ad-99cf-fad77854966e", "ადმინისტრაციული საპროცესო სამართალი", "ადმინისტრაციული დავების განხილვა სასამართლოში", 5, 2},
			{"2c08d8ec-7d3d-5111-beb9-6ab0c7e3bb8a", "შრომის სამართალი", "შრომითი ხელშეკრულება, სამუშაო დრო, შვებულება და შრომითი დავები", 5, 2},
			{"9de68c69-82d6-5e0e-92ae-ef4c96d53f29", "საკორპორაციო სამართალი", "მეწარმეთა შესახებ კანონი, შპს, სააქციო საზოგადოება და მართვა", 5, 2},
			{"1d4cf109-d97e-59ec-8614-f35c7c1512eb", "საოჯახო და მემკვიდრეობითი სამართალი", "ქორწინება, ალიმენტი, კანონით და ანდერძით მემკვიდრეობა", 5, 2},
			{"44ff65a6-aefb-56b2-bc3c-3d89b32c13cf", "ადამიანის უფლებათა საერთაშორისო სამართალი", "ევროპული კონვენცია და სტრასბურგის სასამართლოს პრეცედენტები", 5, 2},
			{"3561676a-7d25-5e51-8415-9cbcaca98d3e", "ევროკავშირის სამართალი", "ევროკავშირის ინსტიტუტები, შიდა ბაზარი და ასოცირების შეთანხმება", 5, 2},
			{"a5c48da7-a0f1-564d-b250-85d1c91981d2", "საბანკო და საფინანსო სამართალი", "საფინანსო სექტორის რეგულირება და ეროვნული ბანკის ფუნქციები", 4, 2},
			{"59489169-223f-5153-bfaf-b9a275651502", "სამართლებრივი წერა და კვლევა", "იურიდიული დოკუმენტების შედგენა და სასამართლო პრაქტიკის ანალიზი", 4, 2},

			// --- Course 3: Social & Political Sciences (20 subjects) ---
			{"248b77be-c40e-5fad-be79-673d0d606b6c", "შესავალი პოლიტიკის მეცნიერებაში", "სახელმწიფო, ხელისუფლება, პოლიტიკური იდეოლოგიები და რეჟიმები", 5, 3},
			{"28285207-7835-5936-b20a-143de9d9e148", "საერთაშორისო ურთიერთობების თეორია", "რეალიზმი, ლიბერალიზმი, კონსტრუქტივიზმი და გლობალური პოლიტიკა", 6, 3},
			{"d63700d5-6ecc-5963-84e5-7ee9f0a6d702", "შესავალი სოციოლოგიაში", "სოციალური სტრუქტურა, კულტურა, სოციალიზაცია და სოციალური უთანასწორობა", 5, 3},
			{"5c308702-47e9-57ec-9e04-f91a67b88d5b", "ზოგადი ფსიქოლოგიის საფუძვლები", "აღქმა, მეხსიერება, აზროვნება, ემოციები და პიროვნების თეორიები", 6, 3},
			{"b8d885b7-f546-5002-9e0d-999d2c5a6bc3", "სოციალური ფსიქოლოგია", "სოციალური გავლენა, სტერეოტიპები, ჯგუფური ქცევა და ატიტუდები", 5, 3},
			{"21c64d64-9194-5d4b-8353-75cfc55a9a7c", "კვლევის თვისებრივი და რაოდენობრივი მეთოდები", "სოციოლოგიური გამოკითხვა, ინტერვიუ, ფოკუს ჯგუფები და მონაცემთა ანალიზი", 6, 3},
			{"87101197-b86b-5401-ac95-dfdbacb4b241", "შედარებითი პოლიტიკა", "დემოკრატიული და ავტორიტარული სისტემების შედარებითი ანალიზი", 5, 3},
			{"e2642acc-03ac-54c9-ad15-82d5d7b20a89", "საერთაშორისო ორგანიზაციები", "გაერო, ნატო, ევროკავშირი, ეუთო და რეგიონული ორგანიზაციები", 5, 3},
			{"710edd27-ef05-52d4-a062-518ed7a71a7d", "დიპლომატიის ისტორია და პრაქტიკა", "დიპლომატიური პროტოკოლი, მოლაპარაკებები და საგარეო პოლიტიკის ანალიზი", 5, 3},
			{"e364981c-890a-5a3b-b14d-5393c7ff97a1", "ჟურნისტიკის საფუძვლები", "ახალი ამბების წერა, რეპორტაჟი, ფაქტების გადამოწმება და მედია სტანდარტები", 5, 3},
			{"bf5f1ddb-3e62-57ce-ad26-93728cd65e06", "მასობრივი კომუნიკაციის თეორიები", "მედიის გავლენა საზოგადოებაზე, დღის წესრიგის შექმნა და პროპაგანდა", 5, 3},
			{"d892fd56-b6ea-5e5d-8f93-7271a5659ef9", "საზოგადოებასთან ურთიერთობა (PR)", "სტრატეგიული კომუნიკაცია, კრიზისული PR და ბრენდის იმიჯი", 5, 3},
			{"d99173c5-faa2-5184-93c2-63b9b916a538", "კონფლიქტების ანალიზი და მართვა", "კონფლიქტების წარმოშობის მიზეზები, მედიაცია და მშვიდობის მშენებლობა", 5, 3},
			{"65220922-e120-59c0-abda-8ec61521aa13", "საჯარო პოლიტიკის ანალიზი", "პოლიტიკის ფორმულირება, იმპლემენტაცია და შეფასება", 5, 3},
			{"ba62fd05-a062-5db8-a2b8-65689d2d1b7b", "გლობალიზაცია და საერთაშორისო უსაფრთხოება", "თანამედროვე უსაფრთხოების გამოწვევები, კიბერ და ენერგო უსაფრთხოება", 5, 3},
			{"22aa882f-44aa-57d4-b720-765c72b3be54", "პოლიტიკური ფილოსოფია", "პლატონიდან თანამედროვე მოაზროვნეებამდე: სამართლიანობა და თავისუფლება", 5, 3},
			{"06483f3f-bdc0-5061-9aa4-14283906b6c8", "განვითარების ფსიქოლოგია", "ადამიანის კოგნიტური და ემოციური განვითარება ბავშვობიდან ხანდაზმულობამდე", 5, 3},
			{"493706cd-d6e5-5318-bd6e-98981511a985", "მედია სამართალი და ეთიკა", "გამოხატვის თავისუფლება, ცენზურა, ჟურნალისტური ეთიკა და კონფიდენციალურობა", 4, 3},
			{"391140ff-10d7-53be-9a8a-83b03f6b40f8", "კავკასიის გეოპოლიტიკა", "სამხრეთ კავკასიის რეგიონული უსაფრთხოება, ენერგეტიკული პროექტები და პოლიტიკა", 5, 3},
			{"3aa3f0bf-0573-581c-851d-dedd84099bc1", "აკადემიური წერა", "სამეცნიერო ნაშრომის სტრუქტურა, არგუმენტაცია და ციტირების სტანდარტები", 4, 3},
		}

		var subjects []models.Subject
		for _, s := range rawSubjects {
			subj := models.Subject{
				SubjectUUID: s.subjectUUID,
				Name:        s.name,
				Description: s.description,
				Credit:      s.credit,
				CourseID:    courses[s.courseIdx].ID,
			}
			if err := tx.FirstOrCreate(&subj, models.Subject{SubjectUUID: subj.SubjectUUID}).Error; err != nil {
				return err
			}
			subjects = append(subjects, subj)
		}

		// ======== 4. Seed Subject Prerequisites ========
		prerequisites := []models.SubjectPrerequisite{
			// --- Complex Test Setup for Subject 5 (Backend Go) ---
			// Bucket 1: Requires BOTH Databases (Subject 3) AND Frontend (Subject 4)
			{SubjectId: subjects[5].ID, SubjectPrerequisiteId: subjects[3].ID, BucketId: 1},
			{SubjectId: subjects[5].ID, SubjectPrerequisiteId: subjects[4].ID, BucketId: 1},
			// Bucket 2: Requires ONLY OOP (Subject 1)
			{SubjectId: subjects[5].ID, SubjectPrerequisiteId: subjects[1].ID, BucketId: 2},

			// --- Keep other basic chains for broader testing ---
			{SubjectId: subjects[1].ID, SubjectPrerequisiteId: subjects[0].ID, BucketId: 1},   // OOP -> Intro to Prog
			{SubjectId: subjects[2].ID, SubjectPrerequisiteId: subjects[1].ID, BucketId: 1},   // Data Structures -> OOP
			{SubjectId: subjects[11].ID, SubjectPrerequisiteId: subjects[10].ID, BucketId: 1}, // ML -> AI
			{SubjectId: subjects[18].ID, SubjectPrerequisiteId: subjects[6].ID, BucketId: 1},  // Distributed Systems -> Networks

			// Business chains
			{SubjectId: subjects[21].ID, SubjectPrerequisiteId: subjects[20].ID, BucketId: 1}, // Macro -> Micro
			{SubjectId: subjects[23].ID, SubjectPrerequisiteId: subjects[22].ID, BucketId: 1}, // Managerial Acc -> Financial Acc
			{SubjectId: subjects[26].ID, SubjectPrerequisiteId: subjects[22].ID, BucketId: 1}, // Corp Finance -> Financial Acc
			{SubjectId: subjects[30].ID, SubjectPrerequisiteId: subjects[24].ID, BucketId: 1}, // Strategic Mgmt -> Intro Mgmt

			// Law chains
			{SubjectId: subjects[43].ID, SubjectPrerequisiteId: subjects[42].ID, BucketId: 1}, // Property Law -> Civil General
			{SubjectId: subjects[44].ID, SubjectPrerequisiteId: subjects[42].ID, BucketId: 1}, // Obligations -> Civil General
			{SubjectId: subjects[45].ID, SubjectPrerequisiteId: subjects[44].ID, BucketId: 1}, // Contract Law -> Obligations
			{SubjectId: subjects[47].ID, SubjectPrerequisiteId: subjects[46].ID, BucketId: 1}, // Criminal Special -> Criminal General

			// Social Sciences chains
			{SubjectId: subjects[64].ID, SubjectPrerequisiteId: subjects[63].ID, BucketId: 1}, // Social Psych -> General Psych
			{SubjectId: subjects[66].ID, SubjectPrerequisiteId: subjects[60].ID, BucketId: 1}, // Comparative Politics -> Intro PolSci
		}
		for i := range prerequisites {
			if err := tx.FirstOrCreate(&prerequisites[i], models.SubjectPrerequisite{
				SubjectId:             prerequisites[i].SubjectId,
				SubjectPrerequisiteId: prerequisites[i].SubjectPrerequisiteId,
				BucketId:              prerequisites[i].BucketId,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 5. Seed Choosable Subjects ========
		profCounter := 0

		for i, subj := range subjects {
			var subjType models.SubjectType
			var fromSem, toSem models.Semester

			// Every 5th subject in a course (4 per course) + 1 extra = ~5 free subjects available
			if (i+1)%5 == 0 || i%20 == 13 {
				subjType = models.SubjectFree
				fromSem = 1
				toSem = 8 // Available across all semesters so g.beridze sees 5+ free choices
			} else {
				subjType = models.SubjectProfessional
				// Assign 3 professional subjects per semester (1 through 8)
				sem := models.Semester((profCounter/3)%8 + 1)
				fromSem = sem
				toSem = sem
				profCounter++
			}

			cs := models.ChoosableSubjects{
				CourseID:     subj.CourseID,
				SubjectID:    subj.ID,
				SubjectType:  subjType,
				FromSemester: fromSem,
				ToSemester:   toSem,
			}

			if err := tx.FirstOrCreate(&cs, models.ChoosableSubjects{
				CourseID:  cs.CourseID,
				SubjectID: cs.SubjectID,
			}).Error; err != nil {
				return err
			}
		}

		// Cross-faculty free electives (proves Subject -> Course -> Faculty flexibility)
		crossFacultyFree := []models.ChoosableSubjects{
			// CS & Business (School 0) can take Law & Academic Writing (School 1) as free electives
			{CourseID: courses[0].ID, SubjectID: subjects[40].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			{CourseID: courses[0].ID, SubjectID: subjects[79].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			{CourseID: courses[1].ID, SubjectID: subjects[40].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			{CourseID: courses[1].ID, SubjectID: subjects[79].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			// Law & Social Sciences (School 1) can take Intro to Python & Entrepreneurship (School 0) as free electives
			{CourseID: courses[2].ID, SubjectID: subjects[0].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			{CourseID: courses[2].ID, SubjectID: subjects[33].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			{CourseID: courses[3].ID, SubjectID: subjects[0].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
			{CourseID: courses[3].ID, SubjectID: subjects[33].ID, SubjectType: models.SubjectFree, FromSemester: 1, ToSemester: 8},
		}
		for i := range crossFacultyFree {
			if err := tx.FirstOrCreate(&crossFacultyFree[i], models.ChoosableSubjects{
				CourseID:  crossFacultyFree[i].CourseID,
				SubjectID: crossFacultyFree[i].SubjectID,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 6. Seed Lecturers (8 Lecturers - 2 per Course) ========
		lecturers := []models.Lecturer{
			{FirstName: "ლევან", LastName: "ქავთარაძე", Description: "პროგრამული უზრუნველყოფის ინჟინერიის პროფესორი"},
			{FirstName: "ნინო", LastName: "დოლიძე", Description: "მონაცემთა ბაზებისა და ხელოვნური ინტელექტის ლექტორი"},
			{FirstName: "გიორგი", LastName: "მაისურაძე", Description: "ბიზნესის ადმინისტრირებისა და ეკონომიკის დოქტორი"},
			{FirstName: "თამარ", LastName: "ჩხეიძე", Description: "კორპორაციული ფინანსებისა და მარკეტინგის პროფესორი"},
			{FirstName: "დავით", LastName: "კვარაცხელია", Description: "სამოქალაქო და საკორპორაციო სამართლის ასოცირებული პროფესორი"},
			{FirstName: "მარიამ", LastName: "გელაშვილი", Description: "კონსტიტუციური და საერთაშორისო სამართლის დოქტორი"},
			{FirstName: "ალექსანდრე", LastName: "წერეთელი", Description: "საერთაშორისო ურთიერთობებისა და პოლიტიკის მეცნიერების პროფესორი"},
			{FirstName: "ეკატერინე", LastName: "ლომიძე", Description: "სოციალური ფსიქოლოგიისა და კვლევის მეთოდების ლექტორი"},
		}
		for i := range lecturers {
			if err := tx.FirstOrCreate(&lecturers[i], models.Lecturer{
				FirstName: lecturers[i].FirstName,
				LastName:  lecturers[i].LastName,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 7. Seed Subject Groups & Sessions (2 Groups per Subject, Flexible Sessions) ========
		// Note: Subject index `i` maps to:
		//   subjectGroups[i*2]     -> GroupNo 1 (MaxStudent 35)
		//   subjectGroups[i*2 + 1] -> GroupNo 2 (MaxStudent 25)
		var subjectGroups []models.SubjectGroup
		timeSlots := []struct {
			from string
			to   string
		}{
			{"09:00", "11:00"},
			{"11:00", "13:00"},
			{"13:00", "15:00"},
			{"15:00", "17:00"},
			{"17:00", "19:00"},
		}
		totalSessions := 0

		for i, subj := range subjects {
			courseIdx := i / 20
			lecturer1 := lecturers[courseIdx*2]
			lecturer2 := lecturers[courseIdx*2+1]
			slot1 := timeSlots[i%len(timeSlots)]
			slot2 := timeSlots[(i+1)%len(timeSlots)]
			slot3 := timeSlots[(i+2)%len(timeSlots)]
			day1 := int8((i % 5) + 1)
			day2 := int8(((i + 2) % 5) + 1)
			day3 := int8(((i + 3) % 5) + 1)

			groups := []models.SubjectGroup{
				{
					GroupNo:    1,
					SubjectId:  subj.ID,
					MaxStudent: 35,
				},
				{
					GroupNo:    2,
					SubjectId:  subj.ID,
					MaxStudent: 25,
				},
			}

			for j := range groups {
				if err := tx.FirstOrCreate(&groups[j], models.SubjectGroup{
					SubjectId: groups[j].SubjectId,
					GroupNo:   groups[j].GroupNo,
				}).Error; err != nil {
					return err
				}
				subjectGroups = append(subjectGroups, groups[j])
			}

			// Flexible asymmetric session schedules:
			//   - Even i: Group 1 gets 3 sessions across 2 days (4 across 3 days when i%4==0);
			//             Group 2 gets 1 session on day1 (overlapping Group 1's slot1).
			//   - Odd i:  Group 1 gets 2 sessions across 2 days; Group 2 gets 2 sessions across 2 days.
			var sessions []models.SubjectGroupSession
			if i%2 == 0 {
				sessions = append(sessions,
					models.SubjectGroupSession{
						SubjectGroupId: groups[0].ID,
						Day:            day1,
						From:           slot1.from,
						To:             slot1.to,
						LectureType:    models.Lecture,
						LecturerId:     lecturer1.ID,
					},
					models.SubjectGroupSession{
						SubjectGroupId: groups[0].ID,
						Day:            day1,
						From:           slot2.from,
						To:             slot2.to,
						LectureType:    models.Seminar,
						LecturerId:     lecturer2.ID,
					},
					models.SubjectGroupSession{
						SubjectGroupId: groups[0].ID,
						Day:            day2,
						From:           slot2.from,
						To:             slot2.to,
						LectureType:    models.Seminar,
						LecturerId:     lecturer2.ID,
					},
					models.SubjectGroupSession{
						SubjectGroupId: groups[1].ID,
						Day:            day1,
						From:           slot1.from,
						To:             slot1.to,
						LectureType:    models.Seminar,
						LecturerId:     lecturer2.ID,
					},
				)
				if i%4 == 0 {
					sessions = append(sessions, models.SubjectGroupSession{
						SubjectGroupId: groups[0].ID,
						Day:            day3,
						From:           slot3.from,
						To:             slot3.to,
						LectureType:    models.Lecture,
						LecturerId:     lecturer1.ID,
					})
				}
			} else {
				sessions = append(sessions,
					models.SubjectGroupSession{
						SubjectGroupId: groups[0].ID,
						Day:            day1,
						From:           slot1.from,
						To:             slot1.to,
						LectureType:    models.Lecture,
						LecturerId:     lecturer1.ID,
					},
					models.SubjectGroupSession{
						SubjectGroupId: groups[0].ID,
						Day:            day2,
						From:           slot2.from,
						To:             slot2.to,
						LectureType:    models.Seminar,
						LecturerId:     lecturer2.ID,
					},
					models.SubjectGroupSession{
						SubjectGroupId: groups[1].ID,
						Day:            day2,
						From:           slot2.from,
						To:             slot2.to,
						LectureType:    models.Lecture,
						LecturerId:     lecturer1.ID,
					},
					models.SubjectGroupSession{
						SubjectGroupId: groups[1].ID,
						Day:            day3,
						From:           slot3.from,
						To:             slot3.to,
						LectureType:    models.Seminar,
						LecturerId:     lecturer2.ID,
					},
				)
			}

			if err := tx.Create(&sessions).Error; err != nil {
				return err
			}
			totalSessions += len(sessions)
		}

		// ======== 8. Seed Initial Student Priority List ========
		priorities := []models.StudentPriorityList{
			// Student: g.beridze (users[1] - CS)
			// Slot 1: Free Subjects
			{Priority: 1, SubjectGroupId: subjectGroups[0].ID, SlotID: 1, SubjectType: models.SubjectFree, StudentId: users[1].ID},
			{Priority: 2, SubjectGroupId: subjectGroups[2].ID, SlotID: 1, SubjectType: models.SubjectFree, StudentId: users[1].ID},
			// Slot 2: Professional Subjects
			{Priority: 1, SubjectGroupId: subjectGroups[4].ID, SlotID: 1, SubjectType: models.SubjectProfessional, StudentId: users[1].ID},

			// Student: n.kapanadze (users[2] - Law)
			// Slot 1: Professional Subjects
			{Priority: 1, SubjectGroupId: subjectGroups[80].ID, SlotID: 1, SubjectType: models.SubjectProfessional, StudentId: users[2].ID},
			{Priority: 2, SubjectGroupId: subjectGroups[82].ID, SlotID: 1, SubjectType: models.SubjectProfessional, StudentId: users[2].ID},

			// Student: d.maisuradze (users[3] - Business)
			{Priority: 1, SubjectGroupId: subjectGroups[40].ID, SlotID: 1, SubjectType: models.SubjectFree, StudentId: users[3].ID},

			// Student: m.gelashvili (users[4] - Business)
			{Priority: 1, SubjectGroupId: subjectGroups[60].ID, SlotID: 1, SubjectType: models.SubjectProfessional, StudentId: users[4].ID},
		}
		for i := range priorities {
			if err := tx.FirstOrCreate(&priorities[i], models.StudentPriorityList{
				StudentId:      priorities[i].StudentId,
				SubjectGroupId: priorities[i].SubjectGroupId,
				SlotID:         priorities[i].SlotID,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 9. Seed Enrollments ========
		enrollments := []models.EnrollmentTable{
			// --- Historical Passed/Failed records (Should NOT count toward active group capacity) ---
			{Status: models.StatusPassed, SubjectGroupID: subjectGroups[0].ID, Year: 2025, Semester: 1, StudentID: users[1].ID},  // g.beridze passed Subj 0
			{Status: models.StatusPassed, SubjectGroupID: subjectGroups[2].ID, Year: 2025, Semester: 1, StudentID: users[1].ID},  // g.beridze passed Subj 1 (Triggers Bucket 2 for Subj 5)
			{Status: models.StatusPassed, SubjectGroupID: subjectGroups[40].ID, Year: 2025, Semester: 2, StudentID: users[3].ID}, // d.maisuradze passed Bus Subj 20
			{Status: models.StatusFailed, SubjectGroupID: subjectGroups[6].ID, Year: 2025, Semester: 1, StudentID: users[12].ID}, // e.kvaratskhelia failed CS Subj 3 Group 1

			// --- Active CS Enrollments (Tested by cs.manager@university.edu) ---
			// CS Subject 0 (Python): Group 1 gets 3 active students, Group 2 gets 1 active student
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[0].ID, Year: 2026, Semester: 1, StudentID: users[9].ID},
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[0].ID, Year: 2026, Semester: 1, StudentID: users[10].ID},
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[0].ID, Year: 2026, Semester: 1, StudentID: users[11].ID},
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[1].ID, Year: 2026, Semester: 1, StudentID: users[12].ID},

			// CS Subject 1 (Java OOP): Group 1 gets 2 active students, Group 2 has 0 active students
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[2].ID, Year: 2026, Semester: 2, StudentID: users[9].ID},
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[2].ID, Year: 2026, Semester: 2, StudentID: users[10].ID},

			// CS Subject 3 (SQL Databases): Group 1 gets 1 active student (plus 1 failed above -> should return count 1)
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[6].ID, Year: 2026, Semester: 2, StudentID: users[11].ID},

			// --- Active Business Enrollments (Tested by bus.manager@university.edu) ---
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[40].ID, Year: 2026, Semester: 1, StudentID: users[3].ID}, // Bus Subj 20 Group 1
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[41].ID, Year: 2026, Semester: 1, StudentID: users[4].ID}, // Bus Subj 20 Group 2
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[42].ID, Year: 2026, Semester: 2, StudentID: users[4].ID}, // Bus Subj 21 Group 1

			// --- Active Law Enrollment ---
			{Status: models.StatusActive, SubjectGroupID: subjectGroups[80].ID, Year: 2026, Semester: 1, StudentID: users[2].ID}, // Law Subj 40 Group 1
		}
		for i := range enrollments {
			if err := tx.FirstOrCreate(&enrollments[i], models.EnrollmentTable{
				StudentID:      enrollments[i].StudentID,
				SubjectGroupID: enrollments[i].SubjectGroupID,
				Year:           enrollments[i].Year,
				Semester:       enrollments[i].Semester,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 10. Seed Lecturer Ratings ========
		if len(users) == 0 {
			return fmt.Errorf("cannot seed lecturer ratings: no users were seeded")
		}

		for i, lec := range lecturers {
			userID := users[i%len(users)].ID

			rating := models.LecturerRating{
				LecturerId: lec.ID,
				Rating:     int16(4 + (i % 2)),
				UserID:     userID,
			}

			if err := tx.FirstOrCreate(&rating, models.LecturerRating{
				LecturerId: rating.LecturerId,
				UserID:     rating.UserID,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 11. Seed Subject Recommendations ========
		recommendations := []models.SubjectRecommendation{
			{SubjectId: subjects[0].ID, UserID: users[1].ID, VoteType: models.Like},
			{SubjectId: subjects[1].ID, UserID: users[1].ID, VoteType: models.Like},
			{SubjectId: subjects[20].ID, UserID: users[3].ID, VoteType: models.Like},
			{SubjectId: subjects[40].ID, UserID: users[2].ID, VoteType: models.Like},
		}
		for i := range recommendations {
			if err := tx.FirstOrCreate(&recommendations[i], models.SubjectRecommendation{
				SubjectId: recommendations[i].SubjectId,
				UserID:    recommendations[i].UserID,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 12. Seed Subject Difficulties (All 80 Subjects) ========
		if len(users) == 0 {
			return fmt.Errorf("cannot seed subject difficulties: no users were seeded")
		}

		for i, subj := range subjects {
			userID := users[i%len(users)].ID

			diff := models.SubjectDifficulty{
				SubjectId:       subj.ID,
				DifficultyScale: int16(2 + (i % 4)),
				UserID:          userID,
			}

			if err := tx.FirstOrCreate(&diff, models.SubjectDifficulty{
				SubjectId: diff.SubjectId,
				UserID:    diff.UserID,
			}).Error; err != nil {
				return err
			}
		}

		// ======== 14. Seed Student Subject Allowances ========
		for _, user := range users {
			if user.Role != models.RoleStudent {
				continue
			}

			for sem := models.Semester(1); sem <= 8; sem++ {
				// Default allowances for other students
				profAllowance := int(1 + (sem % 2))
				freeAllowance := int(2 - (sem % 2))

				// Specific override for g.beridze@university.edu (1 Professional, 2 Free)
				if user.Email == "g.beridze@university.edu" {
					profAllowance = 1
					freeAllowance = 2
				}

				allowance := models.StudentSubjectAllowance{
					StudentId:                    user.ID,
					ProfessionalSubjectAllowance: profAllowance,
					FreeSubjectAllowance:         freeAllowance,
					Semester:                     sem,
				}

				if err := tx.FirstOrCreate(&allowance, models.StudentSubjectAllowance{
					StudentId: allowance.StudentId,
					Semester:  allowance.Semester,
				}).Error; err != nil {
					return err
				}
			}
		}

		log.Printf("[INFO] Database seeded successfully with 2 schools, 4 courses, 80 subjects, %d subject groups, %d sessions, 2 coordinators, 3 managers, 9 students, and cross-faculty electives!", len(subjectGroups), totalSessions)
		return nil
	})
}
