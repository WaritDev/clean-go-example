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
	ImageName         string  `json:"imageName"`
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
	ImageName         string  `json:"imageName"`
	ImageURL          string  `json:"imageUrl" db:"image_url"`
	ApplicationInfoId string  `json:"applicationInfoId" db:"app_info_id"`
	CreatedAt         string  `json:"createdAt" db:"created_at"`
	UpdatedAt         string  `json:"updatedAt" db:"updated_at"`
}

type NisitInfoFormResponse struct {
	ID                    string  `json:"id" db:"id"`
	NisitId               string  `json:"nisitId" db:"nisit_id"`
	Name                  string  `json:"name" db:"name"`
	Lastname              string  `json:"lastname" db:"lastname"`
	Nickname              string  `json:"nickname" db:"nickname"`
	TypeOfDpm             string  `json:"typeOfDpm" db:"type_of_dpm"`
	PhoneNumber           string  `json:"phoneNumber" db:"phone_number"`
	CurrentLiving         string  `json:"currentLiving" db:"current_living"`
	ImageBucket           string  `json:"imageBucket"`
	ImageName             string  `json:"imageName"`
	ImageURL              string  `json:"imageUrl" db:"image_url"`
	Grade                 float64 `json:"grade" db:"grade"`
	SocialContact         string  `json:"socialContact" db:"social_contact"`
	Expected              string  `json:"expected" db:"expected"`
	WhyCnc                string  `json:"whyCnc" db:"why_cnc"`
	MBTI                  string  `json:"mbti" db:"mbti"`
	Clubs                 string  `json:"clubs" db:"clubs"`
	Tools                 string  `json:"tools" db:"tools"`
	Projects              string  `json:"projects" db:"projects"`
	Interests             string  `json:"interests" db:"interests"`
	Hobbies               string  `json:"hobbies" db:"hobbies"`
	NisitYearParticipated int     `json:"nisitYearParticipated" db:"nisit_year_participated"`
	TranscriptBucket      string  `json:"transcriptBucket"`
	TranscriptName        string  `json:"transcriptName"`
	TranscriptURL         string  `json:"transcriptUrl" db:"transcript_url"`
}
