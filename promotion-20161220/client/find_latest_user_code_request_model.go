// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindLatestUserCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliuid(v int64) *FindLatestUserCodeRequest
	GetAliuid() *int64
	SetDefinitionCode(v string) *FindLatestUserCodeRequest
	GetDefinitionCode() *string
}

type FindLatestUserCodeRequest struct {
	// This parameter is required.
	Aliuid *int64 `json:"aliuid,omitempty" xml:"aliuid,omitempty"`
	// This parameter is required.
	DefinitionCode *string `json:"definitionCode,omitempty" xml:"definitionCode,omitempty"`
}

func (s FindLatestUserCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s FindLatestUserCodeRequest) GoString() string {
	return s.String()
}

func (s *FindLatestUserCodeRequest) GetAliuid() *int64 {
	return s.Aliuid
}

func (s *FindLatestUserCodeRequest) GetDefinitionCode() *string {
	return s.DefinitionCode
}

func (s *FindLatestUserCodeRequest) SetAliuid(v int64) *FindLatestUserCodeRequest {
	s.Aliuid = &v
	return s
}

func (s *FindLatestUserCodeRequest) SetDefinitionCode(v string) *FindLatestUserCodeRequest {
	s.DefinitionCode = &v
	return s
}

func (s *FindLatestUserCodeRequest) Validate() error {
	return dara.Validate(s)
}
