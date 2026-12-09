// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartProcessInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *StartProcessInstanceRequest
	GetAction() *string
	SetComments(v string) *StartProcessInstanceRequest
	GetComments() *string
	SetEmail(v string) *StartProcessInstanceRequest
	GetEmail() *string
	SetExpectedParallelismNumber(v int32) *StartProcessInstanceRequest
	GetExpectedParallelismNumber() *int32
	SetInterval(v string) *StartProcessInstanceRequest
	GetInterval() *string
	SetIsProd(v bool) *StartProcessInstanceRequest
	GetIsProd() *bool
	SetProcessDefinitionCode(v int64) *StartProcessInstanceRequest
	GetProcessDefinitionCode() *int64
	SetProductNamespace(v string) *StartProcessInstanceRequest
	GetProductNamespace() *string
	SetRegionId(v string) *StartProcessInstanceRequest
	GetRegionId() *string
	SetRunMode(v string) *StartProcessInstanceRequest
	GetRunMode() *string
	SetRuntimeQueue(v string) *StartProcessInstanceRequest
	GetRuntimeQueue() *string
	SetVersionHashCode(v string) *StartProcessInstanceRequest
	GetVersionHashCode() *string
	SetVersionNumber(v int32) *StartProcessInstanceRequest
	GetVersionNumber() *int32
}

type StartProcessInstanceRequest struct {
	// The trigger method of the workflow.
	//
	// example:
	//
	// BACKFILL
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The remarks.
	//
	// example:
	//
	// back fill test
	Comments *string `json:"comments,omitempty" xml:"comments,omitempty"`
	// The email address for receiving alert notifications.
	//
	// example:
	//
	// ops@example.com
	Email *string `json:"email,omitempty" xml:"email,omitempty"`
	// The expected concurrency.
	//
	// example:
	//
	// 2
	ExpectedParallelismNumber *int32 `json:"expectedParallelismNumber,omitempty" xml:"expectedParallelismNumber,omitempty"`
	// The business time range for data backfill.
	//
	// example:
	//
	// 2026-12-01 00:00:00,2026-12-03 23:59:59
	Interval *string `json:"interval,omitempty" xml:"interval,omitempty"`
	// Specifies whether the workflow runs in the production environment.
	//
	// example:
	//
	// false
	IsProd *bool `json:"isProd,omitempty" xml:"isProd,omitempty"`
	// The workflow definition ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12***********
	ProcessDefinitionCode *int64 `json:"processDefinitionCode,omitempty" xml:"processDefinitionCode,omitempty"`
	// The product code.
	//
	// This parameter is required.
	//
	// example:
	//
	// SS
	ProductNamespace *string `json:"productNamespace,omitempty" xml:"productNamespace,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The execution strategy.
	//
	// example:
	//
	// RUN_MODE_PARALLEL
	RunMode *string `json:"runMode,omitempty" xml:"runMode,omitempty"`
	// The runtime queue.
	//
	// example:
	//
	// root_queue
	RuntimeQueue *string `json:"runtimeQueue,omitempty" xml:"runtimeQueue,omitempty"`
	// The version hash code.
	//
	// example:
	//
	// dh*********
	VersionHashCode *string `json:"versionHashCode,omitempty" xml:"versionHashCode,omitempty"`
	// The version number of the workflow definition.
	//
	// example:
	//
	// 1
	VersionNumber *int32 `json:"versionNumber,omitempty" xml:"versionNumber,omitempty"`
}

func (s StartProcessInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s StartProcessInstanceRequest) GoString() string {
	return s.String()
}

func (s *StartProcessInstanceRequest) GetAction() *string {
	return s.Action
}

func (s *StartProcessInstanceRequest) GetComments() *string {
	return s.Comments
}

func (s *StartProcessInstanceRequest) GetEmail() *string {
	return s.Email
}

func (s *StartProcessInstanceRequest) GetExpectedParallelismNumber() *int32 {
	return s.ExpectedParallelismNumber
}

func (s *StartProcessInstanceRequest) GetInterval() *string {
	return s.Interval
}

func (s *StartProcessInstanceRequest) GetIsProd() *bool {
	return s.IsProd
}

func (s *StartProcessInstanceRequest) GetProcessDefinitionCode() *int64 {
	return s.ProcessDefinitionCode
}

func (s *StartProcessInstanceRequest) GetProductNamespace() *string {
	return s.ProductNamespace
}

func (s *StartProcessInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StartProcessInstanceRequest) GetRunMode() *string {
	return s.RunMode
}

func (s *StartProcessInstanceRequest) GetRuntimeQueue() *string {
	return s.RuntimeQueue
}

func (s *StartProcessInstanceRequest) GetVersionHashCode() *string {
	return s.VersionHashCode
}

func (s *StartProcessInstanceRequest) GetVersionNumber() *int32 {
	return s.VersionNumber
}

func (s *StartProcessInstanceRequest) SetAction(v string) *StartProcessInstanceRequest {
	s.Action = &v
	return s
}

func (s *StartProcessInstanceRequest) SetComments(v string) *StartProcessInstanceRequest {
	s.Comments = &v
	return s
}

func (s *StartProcessInstanceRequest) SetEmail(v string) *StartProcessInstanceRequest {
	s.Email = &v
	return s
}

func (s *StartProcessInstanceRequest) SetExpectedParallelismNumber(v int32) *StartProcessInstanceRequest {
	s.ExpectedParallelismNumber = &v
	return s
}

func (s *StartProcessInstanceRequest) SetInterval(v string) *StartProcessInstanceRequest {
	s.Interval = &v
	return s
}

func (s *StartProcessInstanceRequest) SetIsProd(v bool) *StartProcessInstanceRequest {
	s.IsProd = &v
	return s
}

func (s *StartProcessInstanceRequest) SetProcessDefinitionCode(v int64) *StartProcessInstanceRequest {
	s.ProcessDefinitionCode = &v
	return s
}

func (s *StartProcessInstanceRequest) SetProductNamespace(v string) *StartProcessInstanceRequest {
	s.ProductNamespace = &v
	return s
}

func (s *StartProcessInstanceRequest) SetRegionId(v string) *StartProcessInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *StartProcessInstanceRequest) SetRunMode(v string) *StartProcessInstanceRequest {
	s.RunMode = &v
	return s
}

func (s *StartProcessInstanceRequest) SetRuntimeQueue(v string) *StartProcessInstanceRequest {
	s.RuntimeQueue = &v
	return s
}

func (s *StartProcessInstanceRequest) SetVersionHashCode(v string) *StartProcessInstanceRequest {
	s.VersionHashCode = &v
	return s
}

func (s *StartProcessInstanceRequest) SetVersionNumber(v int32) *StartProcessInstanceRequest {
	s.VersionNumber = &v
	return s
}

func (s *StartProcessInstanceRequest) Validate() error {
	return dara.Validate(s)
}
