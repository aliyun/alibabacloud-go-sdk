// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPurchaseStaticIPInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PurchaseStaticIPInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PurchaseStaticIPInstanceResponse
	GetStatusCode() *int32
	SetBody(v *PurchaseStaticIPInstanceResponseBody) *PurchaseStaticIPInstanceResponse
	GetBody() *PurchaseStaticIPInstanceResponseBody
}

type PurchaseStaticIPInstanceResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PurchaseStaticIPInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PurchaseStaticIPInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s PurchaseStaticIPInstanceResponse) GoString() string {
	return s.String()
}

func (s *PurchaseStaticIPInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PurchaseStaticIPInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PurchaseStaticIPInstanceResponse) GetBody() *PurchaseStaticIPInstanceResponseBody {
	return s.Body
}

func (s *PurchaseStaticIPInstanceResponse) SetHeaders(v map[string]*string) *PurchaseStaticIPInstanceResponse {
	s.Headers = v
	return s
}

func (s *PurchaseStaticIPInstanceResponse) SetStatusCode(v int32) *PurchaseStaticIPInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *PurchaseStaticIPInstanceResponse) SetBody(v *PurchaseStaticIPInstanceResponseBody) *PurchaseStaticIPInstanceResponse {
	s.Body = v
	return s
}

func (s *PurchaseStaticIPInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
