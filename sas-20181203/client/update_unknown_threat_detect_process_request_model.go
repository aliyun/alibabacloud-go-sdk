// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUnknownThreatDetectProcessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProcessId(v string) *UpdateUnknownThreatDetectProcessRequest
	GetProcessId() *string
	SetRemark(v string) *UpdateUnknownThreatDetectProcessRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *UpdateUnknownThreatDetectProcessRequest
	GetResourceDirectoryAccountId() *int64
}

type UpdateUnknownThreatDetectProcessRequest struct {
	// The process ID.
	//
	// > Note: This parameter is required. If it is not provided, the API returns InvalidId (HTTP 400).
	//
	// example:
	//
	// 2026011210040602108912721603151374234
	ProcessId *string `json:"ProcessId,omitempty" xml:"ProcessId,omitempty"`
	// The remarks.
	//
	// example:
	//
	// remark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UpdateUnknownThreatDetectProcessRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateUnknownThreatDetectProcessRequest) GoString() string {
	return s.String()
}

func (s *UpdateUnknownThreatDetectProcessRequest) GetProcessId() *string {
	return s.ProcessId
}

func (s *UpdateUnknownThreatDetectProcessRequest) GetRemark() *string {
	return s.Remark
}

func (s *UpdateUnknownThreatDetectProcessRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateUnknownThreatDetectProcessRequest) SetProcessId(v string) *UpdateUnknownThreatDetectProcessRequest {
	s.ProcessId = &v
	return s
}

func (s *UpdateUnknownThreatDetectProcessRequest) SetRemark(v string) *UpdateUnknownThreatDetectProcessRequest {
	s.Remark = &v
	return s
}

func (s *UpdateUnknownThreatDetectProcessRequest) SetResourceDirectoryAccountId(v int64) *UpdateUnknownThreatDetectProcessRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateUnknownThreatDetectProcessRequest) Validate() error {
	return dara.Validate(s)
}
