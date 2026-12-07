// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsTopicStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *OnsTopicStatusResponseBodyData) *OnsTopicStatusResponseBody
	GetData() *OnsTopicStatusResponseBodyData
	SetRequestId(v string) *OnsTopicStatusResponseBody
	GetRequestId() *string
}

type OnsTopicStatusResponseBody struct {
	// The data structure that stores the queried topic information.
	Data *OnsTopicStatusResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID. This is a common parameter. Each request ID is unique and can be used to troubleshoot and locate issues.
	//
	// example:
	//
	// 427EE49D-D762-41FB-8F3D-9BAC96C3****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OnsTopicStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OnsTopicStatusResponseBody) GoString() string {
	return s.String()
}

func (s *OnsTopicStatusResponseBody) GetData() *OnsTopicStatusResponseBodyData {
	return s.Data
}

func (s *OnsTopicStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OnsTopicStatusResponseBody) SetData(v *OnsTopicStatusResponseBodyData) *OnsTopicStatusResponseBody {
	s.Data = v
	return s
}

func (s *OnsTopicStatusResponseBody) SetRequestId(v string) *OnsTopicStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *OnsTopicStatusResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OnsTopicStatusResponseBodyData struct {
	// The ready time of the latest message in the current topic. If no messages exist in the topic, the value of this parameter is 0.
	//
	// The value of this parameter is a UNIX timestamp in milliseconds.
	//
	// For more information about ready messages and ready time, see [Glossary](https://help.aliyun.com/document_detail/29533.html).
	//
	// example:
	//
	// 1570864984364
	LastTimeStamp *int64 `json:"LastTimeStamp,omitempty" xml:"LastTimeStamp,omitempty"`
	// The permission code. Valid values:
	//
	// - **2**: Publishing is allowed.
	//
	// - **4**: Subscribing is allowed.
	//
	// - **6**: Publishing and subscribing are allowed.
	//
	// example:
	//
	// 6
	Perm *int32 `json:"Perm,omitempty" xml:"Perm,omitempty"`
	// The total number of messages in all partitions of the current topic.
	//
	// example:
	//
	// 2310
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s OnsTopicStatusResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OnsTopicStatusResponseBodyData) GoString() string {
	return s.String()
}

func (s *OnsTopicStatusResponseBodyData) GetLastTimeStamp() *int64 {
	return s.LastTimeStamp
}

func (s *OnsTopicStatusResponseBodyData) GetPerm() *int32 {
	return s.Perm
}

func (s *OnsTopicStatusResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *OnsTopicStatusResponseBodyData) SetLastTimeStamp(v int64) *OnsTopicStatusResponseBodyData {
	s.LastTimeStamp = &v
	return s
}

func (s *OnsTopicStatusResponseBodyData) SetPerm(v int32) *OnsTopicStatusResponseBodyData {
	s.Perm = &v
	return s
}

func (s *OnsTopicStatusResponseBodyData) SetTotalCount(v int64) *OnsTopicStatusResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *OnsTopicStatusResponseBodyData) Validate() error {
	return dara.Validate(s)
}
