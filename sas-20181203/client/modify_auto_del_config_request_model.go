// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAutoDelConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDays(v int32) *ModifyAutoDelConfigRequest
	GetDays() *int32
	SetResourceDirectoryAccountId(v string) *ModifyAutoDelConfigRequest
	GetResourceDirectoryAccountId() *string
}

type ModifyAutoDelConfigRequest struct {
	// Sets the automatic deletion time for invalid vulnerabilities. Valid values:
	//
	// - 7 days
	//
	// - 30 days
	//
	// - 90 days
	//
	// example:
	//
	// 30
	Days                       *int32  `json:"Days,omitempty" xml:"Days,omitempty"`
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ModifyAutoDelConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAutoDelConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyAutoDelConfigRequest) GetDays() *int32 {
	return s.Days
}

func (s *ModifyAutoDelConfigRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyAutoDelConfigRequest) SetDays(v int32) *ModifyAutoDelConfigRequest {
	s.Days = &v
	return s
}

func (s *ModifyAutoDelConfigRequest) SetResourceDirectoryAccountId(v string) *ModifyAutoDelConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyAutoDelConfigRequest) Validate() error {
	return dara.Validate(s)
}
