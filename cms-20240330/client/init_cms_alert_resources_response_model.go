// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitCmsAlertResourcesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InitCmsAlertResourcesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InitCmsAlertResourcesResponse
	GetStatusCode() *int32
	SetBody(v *InitCmsAlertResourcesResponseBody) *InitCmsAlertResourcesResponse
	GetBody() *InitCmsAlertResourcesResponseBody
}

type InitCmsAlertResourcesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InitCmsAlertResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InitCmsAlertResourcesResponse) String() string {
	return dara.Prettify(s)
}

func (s InitCmsAlertResourcesResponse) GoString() string {
	return s.String()
}

func (s *InitCmsAlertResourcesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InitCmsAlertResourcesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InitCmsAlertResourcesResponse) GetBody() *InitCmsAlertResourcesResponseBody {
	return s.Body
}

func (s *InitCmsAlertResourcesResponse) SetHeaders(v map[string]*string) *InitCmsAlertResourcesResponse {
	s.Headers = v
	return s
}

func (s *InitCmsAlertResourcesResponse) SetStatusCode(v int32) *InitCmsAlertResourcesResponse {
	s.StatusCode = &v
	return s
}

func (s *InitCmsAlertResourcesResponse) SetBody(v *InitCmsAlertResourcesResponseBody) *InitCmsAlertResourcesResponse {
	s.Body = v
	return s
}

func (s *InitCmsAlertResourcesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
