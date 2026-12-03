// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableReplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServerId(v string) *DisableReplicationRequest
	GetServerId() *string
}

type DisableReplicationRequest struct {
	// Protected server ID.
	//
	// example:
	//
	// sr-000cvyfewfi6fzi9zoql
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s DisableReplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableReplicationRequest) GoString() string {
	return s.String()
}

func (s *DisableReplicationRequest) GetServerId() *string {
	return s.ServerId
}

func (s *DisableReplicationRequest) SetServerId(v string) *DisableReplicationRequest {
	s.ServerId = &v
	return s
}

func (s *DisableReplicationRequest) Validate() error {
	return dara.Validate(s)
}
