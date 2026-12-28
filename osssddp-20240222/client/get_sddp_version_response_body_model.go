// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSddpVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v int32) *GetSddpVersionResponseBody
	GetContent() *int32
	SetRequestId(v string) *GetSddpVersionResponseBody
	GetRequestId() *string
}

type GetSddpVersionResponseBody struct {
	// The version number of Sensitive Data Discovery and Protection (SDDP).
	//
	// example:
	//
	// 1
	Content *int32 `json:"Content,omitempty" xml:"Content,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9A5A8001-B192-50DB-A3ED-7BF63D0741C9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetSddpVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSddpVersionResponseBody) GoString() string {
	return s.String()
}

func (s *GetSddpVersionResponseBody) GetContent() *int32 {
	return s.Content
}

func (s *GetSddpVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSddpVersionResponseBody) SetContent(v int32) *GetSddpVersionResponseBody {
	s.Content = &v
	return s
}

func (s *GetSddpVersionResponseBody) SetRequestId(v string) *GetSddpVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSddpVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
