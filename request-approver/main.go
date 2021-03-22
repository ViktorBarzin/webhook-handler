package main

import (
	"flag"
	"time"

	"github.com/golang/glog"
	"github.com/pkg/errors"

	"viktorbarzin/webhook-handler/consumer"
	"viktorbarzin/webhook-handler/producer"
)

const (
	BootstrapServer = "kafka.kafka.svc.cluster.local"
	GroupID         = "request-approver"
	SubscribedTopic = "topic"
)

func main() {
	if err := run(); err != nil {
		glog.Fatalf("Run failed: %s", err.Error())
	}
}

func run() error {
	flag.Set("logtostderr", "true")
	flag.Set("stderrthreshold", "WARNING")
	flag.Set("v", "2")
	flag.Parse()

	go produce()

	consumer, err := consumer.InitConsumer(BootstrapServer, SubscribedTopic, "test-consumer")
	defer consumer.Close()
	if err != nil {
		return errors.Wrapf(err, "failed to create consumer")
	}
	for {
		e, err := consumer.ReadMessage(-1)
		if err != nil {
			return errors.Wrapf(err, "reading from topic failed")
		}
		if _, err := consumer.CommitMessage(e); err != nil {
			glog.Warningf("failed to commit message: %s", string(e.Value))
			continue
		}
		glog.Infof("Message on %s: %s", e.TopicPartition, string(e.Value))
	}
}

func pollSleep() {
	time.Sleep(time.Second * 50)
}

func produce() error {
	glog.Info("Producing...")
	p, err := producer.InitProducer(BootstrapServer)
	if err != nil {
		return errors.Wrapf(err, "failed to init producer")
	}
	err = producer.Produce(p, SubscribedTopic, []byte("Test message: "+time.Now().String()))
	if err != nil {
		return errors.Wrapf(err, "failed to send message")
	}
	return nil
}
