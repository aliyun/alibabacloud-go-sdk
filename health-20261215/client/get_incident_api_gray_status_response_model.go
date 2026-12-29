// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentApiGrayStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetIncidentApiGrayStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetIncidentApiGrayStatusResponse
	GetStatusCode() *int32
	SetBody(v *GetIncidentApiGrayStatusResponseBody) *GetIncidentApiGrayStatusResponse
	GetBody() *GetIncidentApiGrayStatusResponseBody
}

type GetIncidentApiGrayStatusResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetIncidentApiGrayStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetIncidentApiGrayStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentApiGrayStatusResponse) GoString() string {
	return s.String()
}

func (s *GetIncidentApiGrayStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetIncidentApiGrayStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetIncidentApiGrayStatusResponse) GetBody() *GetIncidentApiGrayStatusResponseBody {
	return s.Body
}

func (s *GetIncidentApiGrayStatusResponse) SetHeaders(v map[string]*string) *GetIncidentApiGrayStatusResponse {
	s.Headers = v
	return s
}

func (s *GetIncidentApiGrayStatusResponse) SetStatusCode(v int32) *GetIncidentApiGrayStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponse) SetBody(v *GetIncidentApiGrayStatusResponseBody) *GetIncidentApiGrayStatusResponse {
	s.Body = v
	return s
}

func (s *GetIncidentApiGrayStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
