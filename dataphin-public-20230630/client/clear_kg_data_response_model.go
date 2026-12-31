// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearKgDataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ClearKgDataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ClearKgDataResponse
	GetStatusCode() *int32
	SetBody(v *ClearKgDataResponseBody) *ClearKgDataResponse
	GetBody() *ClearKgDataResponseBody
}

type ClearKgDataResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ClearKgDataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ClearKgDataResponse) String() string {
	return dara.Prettify(s)
}

func (s ClearKgDataResponse) GoString() string {
	return s.String()
}

func (s *ClearKgDataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ClearKgDataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ClearKgDataResponse) GetBody() *ClearKgDataResponseBody {
	return s.Body
}

func (s *ClearKgDataResponse) SetHeaders(v map[string]*string) *ClearKgDataResponse {
	s.Headers = v
	return s
}

func (s *ClearKgDataResponse) SetStatusCode(v int32) *ClearKgDataResponse {
	s.StatusCode = &v
	return s
}

func (s *ClearKgDataResponse) SetBody(v *ClearKgDataResponseBody) *ClearKgDataResponse {
	s.Body = v
	return s
}

func (s *ClearKgDataResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
