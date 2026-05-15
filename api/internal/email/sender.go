package email

type EmailSender interface {
	SendProjectInvitation(to string, data InvitationEmailData) error
}

type InvitationEmailData struct {
	InviterName string
	ProjectName string
	Role        string
	InviteLink  string
	ExpiresIn   int
}