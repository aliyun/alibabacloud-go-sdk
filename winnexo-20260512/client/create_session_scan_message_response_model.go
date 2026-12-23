// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanMessageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSessionScanMessageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSessionScanMessageResponse
	GetStatusCode() *int32
	SetBody(v *CreateSessionScanMessageResponseBody) *CreateSessionScanMessageResponse
	GetBody() *CreateSessionScanMessageResponseBody
}

type CreateSessionScanMessageResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSessionScanMessageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSessionScanMessageResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanMessageResponse) GoString() string {
	return s.String()
}

func (s *CreateSessionScanMessageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSessionScanMessageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSessionScanMessageResponse) GetBody() *CreateSessionScanMessageResponseBody {
	return s.Body
}

func (s *CreateSessionScanMessageResponse) SetHeaders(v map[string]*string) *CreateSessionScanMessageResponse {
	s.Headers = v
	return s
}

func (s *CreateSessionScanMessageResponse) SetStatusCode(v int32) *CreateSessionScanMessageResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSessionScanMessageResponse) SetBody(v *CreateSessionScanMessageResponseBody) *CreateSessionScanMessageResponse {
	s.Body = v
	return s
}

func (s *CreateSessionScanMessageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
