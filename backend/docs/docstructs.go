package docs

import (
	"gopkg.in/guregu/null.v4"
)

/*
These Structs are used only to supplement auto generated swagger docs and to unpack the sent json for specific routes
*/

type Changeusermail struct {
	Email string `json:"email"`
}

type ChangeUserPassword struct {
	OldPassword string `json:"oldpassword"`
	Password    string `json:"password"`
}

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SoftDeleteItem struct {
	ItemID int32 `json:"itemid"`
}

type DeletePurchase struct {
	OrderID int `json:"orderid"`
}

type SetPasswordResetToken struct {
	Email string `json:"email"`
}

type ResetPassword struct {
	ResetToken string `json:"resettoken"`
	Password   string `json:"password"`
}

type VerifyMail struct {
	ConfirmationToken string `json:"confirmationtoken"`
}

type SignupStruct struct {
	Organisation string      `json:"organisation"`
	Email        string      `json:"email"`
	Password     string      `json:"password"`
	Firstname    string      `json:"firstname"`
	Lastname     string      `json:"lastname"`
	Roleid       int32       `json:"roleid"`
	Telephone    null.String `json:"telephone"`
}

type CreateProfile struct {
	SupertokensUserid string `json:"supertokens_userid"`
	Organisation      string `json:"organisation"`
	Firstname         string `json:"firstname"`
	Lastname          string `json:"lastname"`
	Telephone         string `json:"telephone"`
}

type Roles struct {
	Roles []string `json:"roles"`
}
