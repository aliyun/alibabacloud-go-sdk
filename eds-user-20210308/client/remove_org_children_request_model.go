// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveOrgChildrenRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *RemoveOrgChildrenRequest
	GetBusinessChannel() *string
	SetOrgId(v string) *RemoveOrgChildrenRequest
	GetOrgId() *string
}

type RemoveOrgChildrenRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the organization to remove.
	//
	// This parameter is required.
	//
	// example:
	//
	// org-5yy5icj981xe5****
	OrgId *string `json:"OrgId,omitempty" xml:"OrgId,omitempty"`
}

func (s RemoveOrgChildrenRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveOrgChildrenRequest) GoString() string {
	return s.String()
}

func (s *RemoveOrgChildrenRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *RemoveOrgChildrenRequest) GetOrgId() *string {
	return s.OrgId
}

func (s *RemoveOrgChildrenRequest) SetBusinessChannel(v string) *RemoveOrgChildrenRequest {
	s.BusinessChannel = &v
	return s
}

func (s *RemoveOrgChildrenRequest) SetOrgId(v string) *RemoveOrgChildrenRequest {
	s.OrgId = &v
	return s
}

func (s *RemoveOrgChildrenRequest) Validate() error {
	return dara.Validate(s)
}
