package main

import "fmt"

func main() {
	notifiers := []Notifier{
		Email{Address: "Trafalgar sq."},
		SMS{Phone: "+12345"},
	}
	sendAll(notifiers)
}
func sendAll(notifiers []Notifier) {
	for _, notifier := range notifiers {
		notifier.Send()
		tryRetry(notifier)
	}
}
func tryRetry(notifier Notifier) {
	if notifierRetriable, ok := notifier.(Retryable); ok {
		notifierRetriable.Retry()
	}
}

type Notifier interface {
	Send()
}

type Retryable interface {
	Retry()
}

type Email struct {
	Address string
}

func (e Email) Send() {
	fmt.Println("Sending email to", e.Address)
}

type SMS struct {
	Phone string
}

func (s SMS) Send() {
	fmt.Println("Sending SMS to", s.Phone)
}

func (s SMS) Retry() {
	fmt.Println("Retrying SMS to", s.Phone)
}
