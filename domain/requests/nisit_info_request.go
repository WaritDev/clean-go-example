package requests

type NisitInfoCreateRequest struct {
	NisitId               string  `json:"nisitId" validate:"required"`
	Name                  string  `json:"name" validate:"required"`
	Lastname              string  `json:"lastname" validate:"required"`
	Nickname              string  `json:"nickname" validate:"required"`
	TypeOfDpm             string  `json:"typeOfDpm" validate:"required"`
	SocialContact         string  `json:"socialContact" validate:"required"`
	PhoneNumber           string  `json:"phoneNumber" validate:"required"`
	CurrentLiving         string  `json:"currentLiving" validate:"required"`
	ImageURL              string  `json:"imageUrl" validate:"required"`
	Grade                 float64 `json:"grade" validate:"required"`
	Expected              string  `json:"expected" validate:"required"`
	WhyCnc                string  `json:"whyCnc" validate:"required"`
	MBTI                  string  `json:"mbti" validate:"required"`
	Clubs                 string  `json:"clubs" validate:"required"`
	Tools                 string  `json:"tools" validate:"required"`
	Projects              string  `json:"projects" validate:"required"`
	Interests             string  `json:"interests" validate:"required"`
	Hobbies               string  `json:"hobbies" validate:"required"`
	TranscriptURL         string  `json:"transcriptUrl" validate:"required"`
	NisitYearParticipated int     `json:"nisitYearParticipated" validate:"required"`
}

type NisitInfoEditRequest struct {
	NisitId               string  `json:"nisitId" validate:"required"`
	Name                  string  `json:"name" validate:"required"`
	Lastname              string  `json:"lastname" validate:"required"`
	Nickname              string  `json:"nickname" validate:"required"`
	TypeOfDpm             string  `json:"typeOfDpm" validate:"required"`
	SocialContact         string  `json:"socialContact" validate:"required"`
	PhoneNumber           string  `json:"phoneNumber" validate:"required"`
	CurrentLiving         string  `json:"currentLiving" validate:"required"`
	ImageURL              string  `json:"imageUrl" validate:"required"`
	Grade                 float64 `json:"grade" validate:"required"`
	Expected              string  `json:"expected" validate:"required"`
	WhyCnc                string  `json:"whyCnc" validate:"required"`
	MBTI                  string  `json:"mbti" validate:"required"`
	Clubs                 string  `json:"clubs" validate:"required"`
	Tools                 string  `json:"tools" validate:"required"`
	Projects              string  `json:"projects" validate:"required"`
	Interests             string  `json:"interests" validate:"required"`
	Hobbies               string  `json:"hobbies" validate:"required"`
	TranscriptURL         string  `json:"transcriptUrl" validate:"required"`
	NisitYearParticipated int     `json:"nisitYearParticipated" validate:"required"`
}

type NisitInfoFindRequest struct {
	NisitInfoID string `json:"nisitInfoId" validate:"required"`
}

type NisitInfosFilter struct {
	Keyword string `json:"keyword"`
	Year    int    `json:"year"`
}
