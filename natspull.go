package main

import (
	"time"

	"github.com/nats-io/nats.go"
)

func natsPull(nc *nats.Conn, js nats.JetStreamContext) {
	nc.SubscribeSync("sync.subject")
	ch := make(chan *nats.Msg, 10)
	nc.ChanSubscribe("chan.subject", ch)
	nc.ChanQueueSubscribe("chanq.subject", "workers", ch)
	js.PullSubscribe("pull.subject", "durable")
}

// push (keep handler)
func onOrder(m *nats.Msg) {}

func natsPush(nc *nats.Conn) {
	nc.Subscribe("orders.created", onOrder)
	nc.QueueSubscribe("orders.*", "workers", func(m *nats.Msg) {})
}

func cleanup() {}
func nightly() {}

func timers(c interface{ AddFunc(string, func()) }) {
	time.AfterFunc(time.Second, cleanup)
	c.AddFunc("0 2 * * *", nightly)
}
