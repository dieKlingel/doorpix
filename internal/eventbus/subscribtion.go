package eventbus

type Subscribtion struct {
	channel string
	handler func(string, any) error
}
