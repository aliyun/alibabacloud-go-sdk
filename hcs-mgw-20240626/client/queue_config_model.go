// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueueConfig interface {
	dara.Model
	String() string
	GoString() string
	SetQueueAccessId(v string) *QueueConfig
	GetQueueAccessId() *string
	SetQueueAccessKey(v string) *QueueConfig
	GetQueueAccessKey() *string
	SetQueueDomain(v string) *QueueConfig
	GetQueueDomain() *string
	SetQueueName(v string) *QueueConfig
	GetQueueName() *string
	SetQueueRegion(v string) *QueueConfig
	GetQueueRegion() *string
	SetQueueType(v string) *QueueConfig
	GetQueueType() *string
}

type QueueConfig struct {
	// The access key for the message queue.
	//
	// example:
	//
	// ak******
	QueueAccessId *string `json:"QueueAccessId,omitempty" xml:"QueueAccessId,omitempty"`
	// The access key for the message queue.
	//
	// example:
	//
	// sk******
	QueueAccessKey *string `json:"QueueAccessKey,omitempty" xml:"QueueAccessKey,omitempty"`
	// The access domain name of the message queue.
	QueueDomain *string `json:"QueueDomain,omitempty" xml:"QueueDomain,omitempty"`
	// The name of the message queue.
	//
	// example:
	//
	// aws-sqs
	QueueName *string `json:"QueueName,omitempty" xml:"QueueName,omitempty"`
	// The region where the message queue is located.
	//
	// example:
	//
	// ap-southeast-1
	QueueRegion *string `json:"QueueRegion,omitempty" xml:"QueueRegion,omitempty"`
	// The message queue type. The value is aws_sqs for an S3 source and aliyun_smq for an OSS source.
	//
	// example:
	//
	// aws_sqs
	QueueType *string `json:"QueueType,omitempty" xml:"QueueType,omitempty"`
}

func (s QueueConfig) String() string {
	return dara.Prettify(s)
}

func (s QueueConfig) GoString() string {
	return s.String()
}

func (s *QueueConfig) GetQueueAccessId() *string {
	return s.QueueAccessId
}

func (s *QueueConfig) GetQueueAccessKey() *string {
	return s.QueueAccessKey
}

func (s *QueueConfig) GetQueueDomain() *string {
	return s.QueueDomain
}

func (s *QueueConfig) GetQueueName() *string {
	return s.QueueName
}

func (s *QueueConfig) GetQueueRegion() *string {
	return s.QueueRegion
}

func (s *QueueConfig) GetQueueType() *string {
	return s.QueueType
}

func (s *QueueConfig) SetQueueAccessId(v string) *QueueConfig {
	s.QueueAccessId = &v
	return s
}

func (s *QueueConfig) SetQueueAccessKey(v string) *QueueConfig {
	s.QueueAccessKey = &v
	return s
}

func (s *QueueConfig) SetQueueDomain(v string) *QueueConfig {
	s.QueueDomain = &v
	return s
}

func (s *QueueConfig) SetQueueName(v string) *QueueConfig {
	s.QueueName = &v
	return s
}

func (s *QueueConfig) SetQueueRegion(v string) *QueueConfig {
	s.QueueRegion = &v
	return s
}

func (s *QueueConfig) SetQueueType(v string) *QueueConfig {
	s.QueueType = &v
	return s
}

func (s *QueueConfig) Validate() error {
	return dara.Validate(s)
}
