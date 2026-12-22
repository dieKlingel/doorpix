package eventbus

import (
	"path"
	"slices"
	"sync"
)

type Bus struct {
	subscribtions map[string][]*Subscribtion
	mutex         sync.RWMutex
}

func NewBus() *Bus {
	return &Bus{
		subscribtions: make(map[string][]*Subscribtion),
	}
}

func (b *Bus) Emit(channel string, payload any) error {
	subscribtions, err := b.findSubscribtions(channel)
	if err != nil {
		return err
	}

	for _, subscribtion := range subscribtions {
		err := subscribtion.handler(channel, payload)
		if err != nil {
			return err
		}
	}

	return nil
}

func (b *Bus) findSubscribtions(channel string) ([]*Subscribtion, error) {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	subscribtions := []*Subscribtion{}
	for key, value := range b.subscribtions {
		matches, err := path.Match(key, channel)
		if err != nil {
			return nil, err
		}

		if !matches {
			continue
		}

		for _, subscribtion := range value {
			subscribtions = append(subscribtions, subscribtion)
		}
	}

	return subscribtions, nil
}

func (b *Bus) Subscribe(channel string, handler func(string, any) error) *Subscribtion {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if b.subscribtions[channel] == nil {
		b.subscribtions[channel] = make([]*Subscribtion, 0)
	}

	subscribtion := &Subscribtion{
		channel: channel,
		handler: handler,
	}

	b.subscribtions[channel] = append(b.subscribtions[channel], subscribtion)
	return subscribtion
}

func (b *Bus) Unsubscribe(subscribtion *Subscribtion) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	subscribtions := b.subscribtions[subscribtion.channel]
	if subscribtions == nil {
		return nil
	}

	subscribtions = slices.DeleteFunc(subscribtions, func(s *Subscribtion) bool {
		return s == subscribtion
	})

	if len(subscribtions) == 0 {
		delete(b.subscribtions, subscribtion.channel)
	} else {
		b.subscribtions[subscribtion.channel] = subscribtions
	}

	return nil
}
