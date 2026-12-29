// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iNotification interface {
	dara.Model
	String() string
	GoString() string
	SetExtendedMessageURI(v string) *Notification
	GetExtendedMessageURI() *string
	SetMNS(v *MNS) *Notification
	GetMNS() *MNS
	SetRocketMQ(v *RocketMQ) *Notification
	GetRocketMQ() *RocketMQ
}

type Notification struct {
	// Uses an OSS file to receive task notifications. After you provide the file URL, detailed task execution information is written to the file in JSON format. In most cases, you only need to receive message notifications through [EventBridge](https://help.aliyun.com/document_detail/161886.html), [MNS](https://help.aliyun.com/document_detail/27412.html), or [RocketMQ](https://help.aliyun.com/document_detail/29530.html). However, if the task execution information is large, such as in compressed file preview or decompression tasks, you can provide this file URL to obtain the specific task execution results.
	//
	// The OSS URL format is oss://${Bucket}/${Object}. `${Bucket}` is the name of the OSS bucket that resides in the same region as the current project. `${Object}` is the full path of the file, including the file name extension.
	//
	//
	// 	Notice: This file is not used as a message notification method. It serves only as a container for receiving detailed task execution information. Task status information is sent through message notifications. This file contains only the detailed task execution information.
	//
	// example:
	//
	// oss://test-bucket/test-object.json
	ExtendedMessageURI *string `json:"ExtendedMessageURI,omitempty" xml:"ExtendedMessageURI,omitempty"`
	// The MNS notification parameter object.
	MNS *MNS `json:"MNS,omitempty" xml:"MNS,omitempty"`
	// The RocketMQ notification parameter object.
	RocketMQ *RocketMQ `json:"RocketMQ,omitempty" xml:"RocketMQ,omitempty"`
}

func (s Notification) String() string {
	return dara.Prettify(s)
}

func (s Notification) GoString() string {
	return s.String()
}

func (s *Notification) GetExtendedMessageURI() *string {
	return s.ExtendedMessageURI
}

func (s *Notification) GetMNS() *MNS {
	return s.MNS
}

func (s *Notification) GetRocketMQ() *RocketMQ {
	return s.RocketMQ
}

func (s *Notification) SetExtendedMessageURI(v string) *Notification {
	s.ExtendedMessageURI = &v
	return s
}

func (s *Notification) SetMNS(v *MNS) *Notification {
	s.MNS = v
	return s
}

func (s *Notification) SetRocketMQ(v *RocketMQ) *Notification {
	s.RocketMQ = v
	return s
}

func (s *Notification) Validate() error {
	if s.MNS != nil {
		if err := s.MNS.Validate(); err != nil {
			return err
		}
	}
	if s.RocketMQ != nil {
		if err := s.RocketMQ.Validate(); err != nil {
			return err
		}
	}
	return nil
}
