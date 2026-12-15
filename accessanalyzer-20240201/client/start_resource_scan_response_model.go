// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartResourceScanResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StartResourceScanResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StartResourceScanResponse
	GetStatusCode() *int32
	SetBody(v *StartResourceScanResponseBody) *StartResourceScanResponse
	GetBody() *StartResourceScanResponseBody
}

type StartResourceScanResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StartResourceScanResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StartResourceScanResponse) String() string {
	return dara.Prettify(s)
}

func (s StartResourceScanResponse) GoString() string {
	return s.String()
}

func (s *StartResourceScanResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StartResourceScanResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StartResourceScanResponse) GetBody() *StartResourceScanResponseBody {
	return s.Body
}

func (s *StartResourceScanResponse) SetHeaders(v map[string]*string) *StartResourceScanResponse {
	s.Headers = v
	return s
}

func (s *StartResourceScanResponse) SetStatusCode(v int32) *StartResourceScanResponse {
	s.StatusCode = &v
	return s
}

func (s *StartResourceScanResponse) SetBody(v *StartResourceScanResponseBody) *StartResourceScanResponse {
	s.Body = v
	return s
}

func (s *StartResourceScanResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
