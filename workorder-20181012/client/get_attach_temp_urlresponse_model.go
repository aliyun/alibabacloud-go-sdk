// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttachTempURLResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAttachTempURLResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAttachTempURLResponse
	GetStatusCode() *int32
	SetBody(v *GetAttachTempURLResponseBody) *GetAttachTempURLResponse
	GetBody() *GetAttachTempURLResponseBody
}

type GetAttachTempURLResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAttachTempURLResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAttachTempURLResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAttachTempURLResponse) GoString() string {
	return s.String()
}

func (s *GetAttachTempURLResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAttachTempURLResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAttachTempURLResponse) GetBody() *GetAttachTempURLResponseBody {
	return s.Body
}

func (s *GetAttachTempURLResponse) SetHeaders(v map[string]*string) *GetAttachTempURLResponse {
	s.Headers = v
	return s
}

func (s *GetAttachTempURLResponse) SetStatusCode(v int32) *GetAttachTempURLResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAttachTempURLResponse) SetBody(v *GetAttachTempURLResponseBody) *GetAttachTempURLResponse {
	s.Body = v
	return s
}

func (s *GetAttachTempURLResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
