// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClaimCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliuid(v int64) *ClaimCodeRequest
	GetAliuid() *int64
	SetDefinitionCode(v string) *ClaimCodeRequest
	GetDefinitionCode() *string
}

type ClaimCodeRequest struct {
	// This parameter is required.
	Aliuid *int64 `json:"aliuid,omitempty" xml:"aliuid,omitempty"`
	// This parameter is required.
	DefinitionCode *string `json:"definitionCode,omitempty" xml:"definitionCode,omitempty"`
}

func (s ClaimCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s ClaimCodeRequest) GoString() string {
	return s.String()
}

func (s *ClaimCodeRequest) GetAliuid() *int64 {
	return s.Aliuid
}

func (s *ClaimCodeRequest) GetDefinitionCode() *string {
	return s.DefinitionCode
}

func (s *ClaimCodeRequest) SetAliuid(v int64) *ClaimCodeRequest {
	s.Aliuid = &v
	return s
}

func (s *ClaimCodeRequest) SetDefinitionCode(v string) *ClaimCodeRequest {
	s.DefinitionCode = &v
	return s
}

func (s *ClaimCodeRequest) Validate() error {
	return dara.Validate(s)
}
