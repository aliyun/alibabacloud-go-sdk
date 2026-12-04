// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitGraphResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEntityPortraitGraphResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEntityPortraitGraphResponse
	GetStatusCode() *int32
	SetBody(v *GetEntityPortraitGraphResponseBody) *GetEntityPortraitGraphResponse
	GetBody() *GetEntityPortraitGraphResponseBody
}

type GetEntityPortraitGraphResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEntityPortraitGraphResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEntityPortraitGraphResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitGraphResponse) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitGraphResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEntityPortraitGraphResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEntityPortraitGraphResponse) GetBody() *GetEntityPortraitGraphResponseBody {
	return s.Body
}

func (s *GetEntityPortraitGraphResponse) SetHeaders(v map[string]*string) *GetEntityPortraitGraphResponse {
	s.Headers = v
	return s
}

func (s *GetEntityPortraitGraphResponse) SetStatusCode(v int32) *GetEntityPortraitGraphResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEntityPortraitGraphResponse) SetBody(v *GetEntityPortraitGraphResponseBody) *GetEntityPortraitGraphResponse {
	s.Body = v
	return s
}

func (s *GetEntityPortraitGraphResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
