// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyIdpStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *ModifyIdpStatusRequest
	GetBusinessChannel() *string
	SetIdpId(v string) *ModifyIdpStatusRequest
	GetIdpId() *string
	SetStatus(v int64) *ModifyIdpStatusRequest
	GetStatus() *int64
}

type ModifyIdpStatusRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the identity source.
	//
	// example:
	//
	// idp-hlyexfvwert9m8****
	IdpId *string `json:"IdpId,omitempty" xml:"IdpId,omitempty"`
	// The new status of the identity source.
	//
	// example:
	//
	// 1
	Status *int64 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ModifyIdpStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyIdpStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyIdpStatusRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ModifyIdpStatusRequest) GetIdpId() *string {
	return s.IdpId
}

func (s *ModifyIdpStatusRequest) GetStatus() *int64 {
	return s.Status
}

func (s *ModifyIdpStatusRequest) SetBusinessChannel(v string) *ModifyIdpStatusRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ModifyIdpStatusRequest) SetIdpId(v string) *ModifyIdpStatusRequest {
	s.IdpId = &v
	return s
}

func (s *ModifyIdpStatusRequest) SetStatus(v int64) *ModifyIdpStatusRequest {
	s.Status = &v
	return s
}

func (s *ModifyIdpStatusRequest) Validate() error {
	return dara.Validate(s)
}
