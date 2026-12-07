// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateThirdAppSecretsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *OperateThirdAppSecretsRequest
	GetBusinessChannel() *string
	SetOperateType(v string) *OperateThirdAppSecretsRequest
	GetOperateType() *string
}

type OperateThirdAppSecretsRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The type of operation to perform on the third-party application key.
	//
	// example:
	//
	// GENERATE
	OperateType *string `json:"OperateType,omitempty" xml:"OperateType,omitempty"`
}

func (s OperateThirdAppSecretsRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateThirdAppSecretsRequest) GoString() string {
	return s.String()
}

func (s *OperateThirdAppSecretsRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *OperateThirdAppSecretsRequest) GetOperateType() *string {
	return s.OperateType
}

func (s *OperateThirdAppSecretsRequest) SetBusinessChannel(v string) *OperateThirdAppSecretsRequest {
	s.BusinessChannel = &v
	return s
}

func (s *OperateThirdAppSecretsRequest) SetOperateType(v string) *OperateThirdAppSecretsRequest {
	s.OperateType = &v
	return s
}

func (s *OperateThirdAppSecretsRequest) Validate() error {
	return dara.Validate(s)
}
