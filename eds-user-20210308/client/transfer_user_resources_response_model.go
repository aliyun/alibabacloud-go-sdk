// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransferUserResourcesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TransferUserResourcesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TransferUserResourcesResponse
	GetStatusCode() *int32
	SetBody(v *TransferUserResourcesResponseBody) *TransferUserResourcesResponse
	GetBody() *TransferUserResourcesResponseBody
}

type TransferUserResourcesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TransferUserResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TransferUserResourcesResponse) String() string {
	return dara.Prettify(s)
}

func (s TransferUserResourcesResponse) GoString() string {
	return s.String()
}

func (s *TransferUserResourcesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TransferUserResourcesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TransferUserResourcesResponse) GetBody() *TransferUserResourcesResponseBody {
	return s.Body
}

func (s *TransferUserResourcesResponse) SetHeaders(v map[string]*string) *TransferUserResourcesResponse {
	s.Headers = v
	return s
}

func (s *TransferUserResourcesResponse) SetStatusCode(v int32) *TransferUserResourcesResponse {
	s.StatusCode = &v
	return s
}

func (s *TransferUserResourcesResponse) SetBody(v *TransferUserResourcesResponseBody) *TransferUserResourcesResponse {
	s.Body = v
	return s
}

func (s *TransferUserResourcesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
