// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransferUserResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *TransferUserResourcesRequest
	GetBusinessChannel() *string
	SetSourceUser(v string) *TransferUserResourcesRequest
	GetSourceUser() *string
	SetTargetUser(v string) *TransferUserResourcesRequest
	GetTargetUser() *string
}

type TransferUserResourcesRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The identifier of the user from whom resources are transferred.
	//
	// example:
	//
	// 4e7ca1b29d80****
	SourceUser *string `json:"SourceUser,omitempty" xml:"SourceUser,omitempty"`
	// The identifier of the user who accepts the resources.
	//
	// example:
	//
	// 4e7ca1b29d80****i2r
	TargetUser *string `json:"TargetUser,omitempty" xml:"TargetUser,omitempty"`
}

func (s TransferUserResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s TransferUserResourcesRequest) GoString() string {
	return s.String()
}

func (s *TransferUserResourcesRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *TransferUserResourcesRequest) GetSourceUser() *string {
	return s.SourceUser
}

func (s *TransferUserResourcesRequest) GetTargetUser() *string {
	return s.TargetUser
}

func (s *TransferUserResourcesRequest) SetBusinessChannel(v string) *TransferUserResourcesRequest {
	s.BusinessChannel = &v
	return s
}

func (s *TransferUserResourcesRequest) SetSourceUser(v string) *TransferUserResourcesRequest {
	s.SourceUser = &v
	return s
}

func (s *TransferUserResourcesRequest) SetTargetUser(v string) *TransferUserResourcesRequest {
	s.TargetUser = &v
	return s
}

func (s *TransferUserResourcesRequest) Validate() error {
	return dara.Validate(s)
}
