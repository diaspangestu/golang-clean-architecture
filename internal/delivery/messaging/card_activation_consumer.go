package messaging

import (
	"encoding/json"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/sirupsen/logrus"
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/repository"
	"gorm.io/gorm"
)

type CardActivationConsumer struct {
	CardActivationRepo *repository.CardActivationRepository
	Log                *logrus.Logger
	DbCardPro          *gorm.DB
	DbIselin           *gorm.DB
}

func NewCardActivationConsumer(
	repo *repository.CardActivationRepository,
	log *logrus.Logger,
	dbCardPro *gorm.DB,
	dbIselin *gorm.DB,
) *CardActivationConsumer {
	return &CardActivationConsumer{
		CardActivationRepo: repo,
		Log:                log,
		DbCardPro:          dbCardPro,
		DbIselin:           dbIselin,
	}
}

func (c CardActivationConsumer) Consume(message *kafka.Message) error {
	cardActivationEvent := new(model.CardActivationEvent)
	if err := json.Unmarshal(message.Value, cardActivationEvent); err != nil {
		c.Log.WithError(err).Error("error unmarshalling Card Activation Event")
		return err
	}

	if cardActivationEvent.Action == "BrimoCardActivation" {
		if err := c.CardActivationRepo.UpdateBrimoActivation(c.DbCardPro, c.DbIselin, cardActivationEvent); err != nil {
			c.Log.WithError(err).Error("error updating Brimo Activation")
			return err
		}
	}

	// TODO process event
	c.Log.Infof("Received topic users with event: %v from partition %d", *cardActivationEvent, message.TopicPartition.Partition)
	return nil
}
