// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEntityPortraitStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEntityPortraitStatusResponse
	GetStatusCode() *int32
	SetBody(v *GetEntityPortraitStatusResponseBody) *GetEntityPortraitStatusResponse
	GetBody() *GetEntityPortraitStatusResponseBody
}

type GetEntityPortraitStatusResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEntityPortraitStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEntityPortraitStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitStatusResponse) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEntityPortraitStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEntityPortraitStatusResponse) GetBody() *GetEntityPortraitStatusResponseBody {
	return s.Body
}

func (s *GetEntityPortraitStatusResponse) SetHeaders(v map[string]*string) *GetEntityPortraitStatusResponse {
	s.Headers = v
	return s
}

func (s *GetEntityPortraitStatusResponse) SetStatusCode(v int32) *GetEntityPortraitStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEntityPortraitStatusResponse) SetBody(v *GetEntityPortraitStatusResponseBody) *GetEntityPortraitStatusResponse {
	s.Body = v
	return s
}

func (s *GetEntityPortraitStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
