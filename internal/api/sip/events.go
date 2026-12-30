package sip

type IncommingCallEvent struct {
	Id   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
}

type IncommingCallAnsweredEvent struct {
	Id   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
}

type IncommingCallDeclinedEvent struct {
	Id   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
}

type CallStateChangedEvent struct {
	Id        string `json:"id"`
	State     int    `json:"state"`
	StateText string `json:"stateText"`
	Remote    string `json:"remote"`
}

type RegistrationStateChangedEvent struct {
	Status int    `json:"status"`
	Reason string `json:"reason"`
	Code   int    `json:"code"`
}

type InstantMessageReceivedEvent struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Content string `json:"content"`
}
