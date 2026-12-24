// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetObjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpGetObjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpGetObjectResponse
	GetStatusCode() *int32
	SetBody(v *SddpGetObjectResponseBody) *SddpGetObjectResponse
	GetBody() *SddpGetObjectResponseBody
}

type SddpGetObjectResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpGetObjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpGetObjectResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpGetObjectResponse) GoString() string {
	return s.String()
}

func (s *SddpGetObjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpGetObjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpGetObjectResponse) GetBody() *SddpGetObjectResponseBody {
	return s.Body
}

func (s *SddpGetObjectResponse) SetHeaders(v map[string]*string) *SddpGetObjectResponse {
	s.Headers = v
	return s
}

func (s *SddpGetObjectResponse) SetStatusCode(v int32) *SddpGetObjectResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpGetObjectResponse) SetBody(v *SddpGetObjectResponseBody) *SddpGetObjectResponse {
	s.Body = v
	return s
}

func (s *SddpGetObjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
