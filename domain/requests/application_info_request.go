package requests

type ApplicationInfoFindRequest struct {
	ApplicationInfoID		string `json:"applicationId" validate:"required"`
}