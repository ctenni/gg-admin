package rabbitMQTool

import (
	"context"
	"fmt"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/zeromicro/go-zero/core/logx"
	"time"
)

/*
初始化rabbitMQ
*/
func InitRqbbitMQConnection(user, password, host string) (conn *amqp.Connection) {
	url := fmt.Sprintf("amqp://%v:%v@%v", user, password, host)
	conn, err := amqp.Dial(url)
	if err != nil {
		logx.Errorf("初始化rabbitMQ失败,ERR:%+v", err.Error())
		return nil
	}
	logx.Info("初始化rabbitMQ成功")
	return
}

func Write2RabbitMQ(conn *amqp.Connection, contentType, queueName string, data []byte) (err error) {
	if contentType == "" {
		contentType = "application/json"
	}

	ch, err := conn.Channel()

	if err != nil {
		logx.Errorf("Write2RabbitMQ Failed to open a channel rabbitMQ %s  ,ERR:%V", queueName, err.Error())
		return
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		queueName, // name
		false,     // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)

	if err != nil {
		logx.Errorf("Write2RabbitMQ Failed to declare a queue rabbitMQ %s ,ERR:%V", queueName, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = ch.PublishWithContext(ctx,
		"",     // exchange
		q.Name, // routing key
		false,  // mandatory
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  contentType,
			Body:         data,
		})
	if err != nil {
		logx.Errorf("Write2RabbitMQ publish a message rabbitMQ %s failed,ERR:%V", queueName, err.Error())
		return
	}
	logx.Infof("Write2RabbitMQ publish a message rabbitMQ %s成功", queueName)
	return

}

/*
读取1条消息RabbitMQ数据
*/
func ReadOneFromRabbitMQ(conn *amqp.Connection, contentType, queueName string) (data []byte, err error) {

	//defer conn.Close()

	ch, err := conn.Channel()

	if err != nil {
		logx.Errorf("Failed to open a channel,ERR:%v", err.Error())
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		queueName, // name
		false,     // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		logx.Errorf("Failed to declare a queue,ERR:%v", err.Error())
	}
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		logx.Errorf("Failed to register a consumer,ERR:%v", err.Error())
	}
	//阻塞进程，一直读取队列中的消息
	for d := range msgs {
		// 处理消息
		data = d.Body
		logx.Infof("Received a message: %s", data)
		d.Ack(false)
		return

		//// 假设消息处理成功
		//processSuccess := true
		//if processSuccess {
		//	// 确认消息
		//	d.Ack(false)
		//} else {
		//	// 消息处理失败，拒绝消息，不重新入队
		//	d.Nack(false, false)
		//	// 或者，可以选择重新入队消息
		//	// d.Nack(false, true)
		//}
	}
	return
}
