package responses

type NisitInfoResponse struct {
	ID                string  `json:"id" db:"id"`
	UserId            *string `json:"userId" db:"user_id"`
	NisitId           string  `json:"nisitId" db:"nisit_id"`
	Name              string  `json:"name" db:"name"`
	Lastname          string  `json:"lastname" db:"lastname"`
	Nickname          string  `json:"nickname" db:"nickname"`
	TypeOfDpm         string  `json:"typeOfDpm" db:"type_of_dpm"`
	SocialContact     string  `json:"socialContact" validate:"required"`
	PhoneNumber       string  `json:"phoneNumber" db:"phone_number"`
	CurrentLiving     string  `json:"currentLiving" db:"current_living"`
	ImageURL          string  `json:"imageUrl" db:"image_url"`
	ApplicationInfoId string  `json:"applicationInfoId" db:"app_info_id"`
	CreatedAt         string  `json:"createdAt" db:"created_at"`
	UpdatedAt         string  `json:"updatedAt" db:"updated_at"`
}

type NisitInfoWithYearResponse struct {
	ID                string  `json:"id" db:"id"`
	UserId            *string `json:"userId" db:"user_id"`
	NisitId           string  `json:"nisitId" db:"nisit_id"`
	Name              string  `json:"name" db:"name"`
	Lastname          string  `json:"lastname" db:"lastname"`
	Nickname          string  `json:"nickname" db:"nickname"`
	TypeOfDpm         string  `json:"typeOfDpm" db:"type_of_dpm"`
	Year              int     `json:"year" db:"nisit_year_participated"`
	SocialContact     string  `json:"socialContact" validate:"required"`
	PhoneNumber       string  `json:"phoneNumber" db:"phone_number"`
	CurrentLiving     string  `json:"currentLiving" db:"current_living"`
	ImageURL          string  `json:"imageUrl" db:"image_url"`
	ApplicationInfoId string  `json:"applicationInfoId" db:"app_info_id"`
	CreatedAt         string  `json:"createdAt" db:"created_at"`
	UpdatedAt         string  `json:"updatedAt" db:"updated_at"`
}
