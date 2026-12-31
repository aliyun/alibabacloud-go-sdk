// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKgDataClearResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *GetKgDataClearResultRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetKgDataClearResultRequest
	GetOpUserId() *string
	SetTaskId(v string) *GetKgDataClearResultRequest
	GetTaskId() *string
}

type GetKgDataClearResultRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The ID of the data purge task.
	//
	// This parameter is required.
	//
	// example:
	//
	// t01
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetKgDataClearResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetKgDataClearResultRequest) GoString() string {
	return s.String()
}

func (s *GetKgDataClearResultRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetKgDataClearResultRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetKgDataClearResultRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetKgDataClearResultRequest) SetOpTenantId(v int64) *GetKgDataClearResultRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetKgDataClearResultRequest) SetOpUserId(v string) *GetKgDataClearResultRequest {
	s.OpUserId = &v
	return s
}

func (s *GetKgDataClearResultRequest) SetTaskId(v string) *GetKgDataClearResultRequest {
	s.TaskId = &v
	return s
}

func (s *GetKgDataClearResultRequest) Validate() error {
	return dara.Validate(s)
}
