// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttachTempURLRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttachId(v string) *GetAttachTempURLRequest
	GetAttachId() *string
}

type GetAttachTempURLRequest struct {
	// This parameter is required.
	AttachId *string `json:"AttachId,omitempty" xml:"AttachId,omitempty"`
}

func (s GetAttachTempURLRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttachTempURLRequest) GoString() string {
	return s.String()
}

func (s *GetAttachTempURLRequest) GetAttachId() *string {
	return s.AttachId
}

func (s *GetAttachTempURLRequest) SetAttachId(v string) *GetAttachTempURLRequest {
	s.AttachId = &v
	return s
}

func (s *GetAttachTempURLRequest) Validate() error {
	return dara.Validate(s)
}
