// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopPostUserAuditLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSlsRegionId(v string) *StopPostUserAuditLogRequest
	GetSlsRegionId() *string
}

type StopPostUserAuditLogRequest struct {
	// The region ID of Simple Log Service (SLS) used for user audit log delivery.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	SlsRegionId *string `json:"SlsRegionId,omitempty" xml:"SlsRegionId,omitempty"`
}

func (s StopPostUserAuditLogRequest) String() string {
	return dara.Prettify(s)
}

func (s StopPostUserAuditLogRequest) GoString() string {
	return s.String()
}

func (s *StopPostUserAuditLogRequest) GetSlsRegionId() *string {
	return s.SlsRegionId
}

func (s *StopPostUserAuditLogRequest) SetSlsRegionId(v string) *StopPostUserAuditLogRequest {
	s.SlsRegionId = &v
	return s
}

func (s *StopPostUserAuditLogRequest) Validate() error {
	return dara.Validate(s)
}
