// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSharesToExpressSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AddSharesToExpressSyncResponseBody
	GetCode() *string
	SetMessage(v string) *AddSharesToExpressSyncResponseBody
	GetMessage() *string
	SetMnsFullSyncDelay(v int64) *AddSharesToExpressSyncResponseBody
	GetMnsFullSyncDelay() *int64
	SetMnsInnerEndpoint(v string) *AddSharesToExpressSyncResponseBody
	GetMnsInnerEndpoint() *string
	SetMnsPublicEndpoint(v string) *AddSharesToExpressSyncResponseBody
	GetMnsPublicEndpoint() *string
	SetMnsQueues(v string) *AddSharesToExpressSyncResponseBody
	GetMnsQueues() *string
	SetMnsTopic(v string) *AddSharesToExpressSyncResponseBody
	GetMnsTopic() *string
	SetRequestId(v string) *AddSharesToExpressSyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AddSharesToExpressSyncResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *AddSharesToExpressSyncResponseBody
	GetTaskId() *string
}

type AddSharesToExpressSyncResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The latency of the first full synchronization, in seconds.
	//
	// example:
	//
	// 719
	MnsFullSyncDelay *int64 `json:"MnsFullSyncDelay,omitempty" xml:"MnsFullSyncDelay,omitempty"`
	// The internal endpoint of Simple Message Queue (formerly MNS) used by the express synchronization group.
	//
	// example:
	//
	// http://123.mns.cn-hangzhou-internal.aliyuncs.com/
	MnsInnerEndpoint *string `json:"MnsInnerEndpoint,omitempty" xml:"MnsInnerEndpoint,omitempty"`
	// The public endpoint of Simple Message Queue (formerly MNS) used by the express synchronization group.
	//
	// example:
	//
	// http://123.mns.cn-hangzhou.aliyuncs.com/
	MnsPublicEndpoint *string `json:"MnsPublicEndpoint,omitempty" xml:"MnsPublicEndpoint,omitempty"`
	// The Simple Message Queue (formerly MNS) queues used by the express synchronization group.
	//
	// example:
	//
	// sgw-express-sync-queue-gw-0009e51kabuoty9***-341604
	MnsQueues *string `json:"MnsQueues,omitempty" xml:"MnsQueues,omitempty"`
	// The Simple Message Queue (formerly MNS) topic used by the express synchronization group.
	//
	// example:
	//
	// sgw-express-sync-topic-sync-0009e51kabuou08***
	MnsTopic *string `json:"MnsTopic,omitempty" xml:"MnsTopic,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 1EDBC004-6B1C-4511-ACF5-0B4875BA3887
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// t-0001xv7je357xr6ql***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s AddSharesToExpressSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddSharesToExpressSyncResponseBody) GoString() string {
	return s.String()
}

func (s *AddSharesToExpressSyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddSharesToExpressSyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AddSharesToExpressSyncResponseBody) GetMnsFullSyncDelay() *int64 {
	return s.MnsFullSyncDelay
}

func (s *AddSharesToExpressSyncResponseBody) GetMnsInnerEndpoint() *string {
	return s.MnsInnerEndpoint
}

func (s *AddSharesToExpressSyncResponseBody) GetMnsPublicEndpoint() *string {
	return s.MnsPublicEndpoint
}

func (s *AddSharesToExpressSyncResponseBody) GetMnsQueues() *string {
	return s.MnsQueues
}

func (s *AddSharesToExpressSyncResponseBody) GetMnsTopic() *string {
	return s.MnsTopic
}

func (s *AddSharesToExpressSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddSharesToExpressSyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AddSharesToExpressSyncResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *AddSharesToExpressSyncResponseBody) SetCode(v string) *AddSharesToExpressSyncResponseBody {
	s.Code = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetMessage(v string) *AddSharesToExpressSyncResponseBody {
	s.Message = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetMnsFullSyncDelay(v int64) *AddSharesToExpressSyncResponseBody {
	s.MnsFullSyncDelay = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetMnsInnerEndpoint(v string) *AddSharesToExpressSyncResponseBody {
	s.MnsInnerEndpoint = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetMnsPublicEndpoint(v string) *AddSharesToExpressSyncResponseBody {
	s.MnsPublicEndpoint = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetMnsQueues(v string) *AddSharesToExpressSyncResponseBody {
	s.MnsQueues = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetMnsTopic(v string) *AddSharesToExpressSyncResponseBody {
	s.MnsTopic = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetRequestId(v string) *AddSharesToExpressSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetSuccess(v bool) *AddSharesToExpressSyncResponseBody {
	s.Success = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) SetTaskId(v string) *AddSharesToExpressSyncResponseBody {
	s.TaskId = &v
	return s
}

func (s *AddSharesToExpressSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
