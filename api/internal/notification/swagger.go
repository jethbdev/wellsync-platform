package notification

type NotificationResponse struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"user_id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	IsRead    bool   `json:"is_read"`
	ActionURL string `json:"action_url"`
}

type MarkAllAsReadResponse struct {
	Updated uint `json:"updated"`
}

type ListMeta struct {
	Total int `json:"total"`
}

type NotificationEnvelope struct {
	Data NotificationResponse `json:"data"`
}

type NotificationListEnvelope struct {
	Data []NotificationResponse `json:"data"`
	Meta ListMeta               `json:"meta"`
}

type MarkAllAsReadEnvelope struct {
	Data MarkAllAsReadResponse `json:"data"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
