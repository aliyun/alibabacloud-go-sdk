// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAddonAlertTemplatesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAddonAlertTemplatesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAddonAlertTemplatesResponse
	GetStatusCode() *int32
	SetBody(v *GetAddonAlertTemplatesResponseBody) *GetAddonAlertTemplatesResponse
	GetBody() *GetAddonAlertTemplatesResponseBody
}

type GetAddonAlertTemplatesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAddonAlertTemplatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAddonAlertTemplatesResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAddonAlertTemplatesResponse) GoString() string {
	return s.String()
}

func (s *GetAddonAlertTemplatesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAddonAlertTemplatesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAddonAlertTemplatesResponse) GetBody() *GetAddonAlertTemplatesResponseBody {
	return s.Body
}

func (s *GetAddonAlertTemplatesResponse) SetHeaders(v map[string]*string) *GetAddonAlertTemplatesResponse {
	s.Headers = v
	return s
}

func (s *GetAddonAlertTemplatesResponse) SetStatusCode(v int32) *GetAddonAlertTemplatesResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAddonAlertTemplatesResponse) SetBody(v *GetAddonAlertTemplatesResponseBody) *GetAddonAlertTemplatesResponse {
	s.Body = v
	return s
}

func (s *GetAddonAlertTemplatesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
