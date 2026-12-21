// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWatermarkSignTaskResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *GetWatermarkSignTaskResultRequest
	GetClientToken() *string
	SetTaskId(v string) *GetWatermarkSignTaskResultRequest
	GetTaskId() *string
}

type GetWatermarkSignTaskResultRequest struct {
	// The idempotency token.
	//
	// example:
	//
	// 123xxx321
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the combined task returned by the CreateWatermarkSignTask operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 047b8305-9572-4eed-b7fb-8588b989b6e5
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetWatermarkSignTaskResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetWatermarkSignTaskResultRequest) GoString() string {
	return s.String()
}

func (s *GetWatermarkSignTaskResultRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *GetWatermarkSignTaskResultRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetWatermarkSignTaskResultRequest) SetClientToken(v string) *GetWatermarkSignTaskResultRequest {
	s.ClientToken = &v
	return s
}

func (s *GetWatermarkSignTaskResultRequest) SetTaskId(v string) *GetWatermarkSignTaskResultRequest {
	s.TaskId = &v
	return s
}

func (s *GetWatermarkSignTaskResultRequest) Validate() error {
	return dara.Validate(s)
}
