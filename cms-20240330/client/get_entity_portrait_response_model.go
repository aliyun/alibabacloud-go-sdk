// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEntityPortraitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEntityPortraitResponse
	GetStatusCode() *int32
	SetBody(v *GetEntityPortraitResponseBody) *GetEntityPortraitResponse
	GetBody() *GetEntityPortraitResponseBody
}

type GetEntityPortraitResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEntityPortraitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEntityPortraitResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitResponse) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEntityPortraitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEntityPortraitResponse) GetBody() *GetEntityPortraitResponseBody {
	return s.Body
}

func (s *GetEntityPortraitResponse) SetHeaders(v map[string]*string) *GetEntityPortraitResponse {
	s.Headers = v
	return s
}

func (s *GetEntityPortraitResponse) SetStatusCode(v int32) *GetEntityPortraitResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEntityPortraitResponse) SetBody(v *GetEntityPortraitResponseBody) *GetEntityPortraitResponse {
	s.Body = v
	return s
}

func (s *GetEntityPortraitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
