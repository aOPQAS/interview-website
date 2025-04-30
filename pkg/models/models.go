package models

type Student struct {
	ID       string `json:"id" db:"id"` // UUID
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`

	Level      int `json:"level" db:"level"`
	Experience int `json:"experience" db:"experience"`

	IsSubscribed   bool    `json:"is_subscribed" db:"is_subscribed"`
	SubscribedTime float64 `json:"subscribed_time" db:"subscribed_time"`

	CreatedAt float64 `json:"created_at" db:"created_at"`
	UpdatedAt float64 `json:"updated_at" db:"updated_at"`

	Password string `json:"password" db:"password"`
}

type Mentor struct {
	ID       string `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`
	ImageURL string `json:"image_url" db:"image_url"`

	Occupation  string `json:"occupation" db:"occupation"`
	CompanyName string `json:"company_name" db:"company_name"`
	Grade       string `json:"grade" db:"grade"`
	Experience  string `json:"experience" db:"experience"`
	Description string `json:"description" db:"description"`

	Skills   []string `json:"skills" db:"skills"`
	Services []string `json:"services" db:"services"`

	PriceForService int `json:"price_for_service" db:"price_for_service"`

	CreatedAt float64 `json:"created_at" db:"created_at"`
	UpdatedAt float64 `json:"updated_at" db:"updated_at"`
}

type Course struct {
	ID          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	ImageURL    string `json:"image_url" db:"image_url"`

	CoursePrice int `json:"course_price" db:"course_price"`
}

type Chapter struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx" db:"idx"`
	CourseID    string `json:"course_id" db:"course_id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
}

type Theme struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx" db:"idx"`
	ChapterID   string `json:"chapter_id" db:"chapter_id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
}

type Question struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx" db:"idx"`
	ThemeID     string `json:"theme_id" db:"theme_id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	Answer      string `json:"answer" db:"answer"`
}
