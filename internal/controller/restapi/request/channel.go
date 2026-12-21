package request

type ChannelCreate struct {
	OwnerID int64  `json:"owner_id" validate:"required"`
	Name    string `json:"name" validate:"required,min=3,max=50"`
}

type ChannelDelete struct {
	ID int64 `json:"id" validate:"required"`
}
