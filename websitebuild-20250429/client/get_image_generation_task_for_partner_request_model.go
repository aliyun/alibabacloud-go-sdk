// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageGenerationTaskForPartnerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskId(v string) *GetImageGenerationTaskForPartnerRequest
	GetTaskId() *string
}

type GetImageGenerationTaskForPartnerRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// 95495b96-6b2c-4ab6-a0a9-0f318d8c7dd7
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetImageGenerationTaskForPartnerRequest) String() string {
	return dara.Prettify(s)
}

func (s GetImageGenerationTaskForPartnerRequest) GoString() string {
	return s.String()
}

func (s *GetImageGenerationTaskForPartnerRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetImageGenerationTaskForPartnerRequest) SetTaskId(v string) *GetImageGenerationTaskForPartnerRequest {
	s.TaskId = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerRequest) Validate() error {
	return dara.Validate(s)
}
