// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLifecycleRetrieveJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteLifecycleRetrieveJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteLifecycleRetrieveJobResponse
	GetStatusCode() *int32
	SetBody(v *DeleteLifecycleRetrieveJobResponseBody) *DeleteLifecycleRetrieveJobResponse
	GetBody() *DeleteLifecycleRetrieveJobResponseBody
}

type DeleteLifecycleRetrieveJobResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteLifecycleRetrieveJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteLifecycleRetrieveJobResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteLifecycleRetrieveJobResponse) GoString() string {
	return s.String()
}

func (s *DeleteLifecycleRetrieveJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteLifecycleRetrieveJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteLifecycleRetrieveJobResponse) GetBody() *DeleteLifecycleRetrieveJobResponseBody {
	return s.Body
}

func (s *DeleteLifecycleRetrieveJobResponse) SetHeaders(v map[string]*string) *DeleteLifecycleRetrieveJobResponse {
	s.Headers = v
	return s
}

func (s *DeleteLifecycleRetrieveJobResponse) SetStatusCode(v int32) *DeleteLifecycleRetrieveJobResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteLifecycleRetrieveJobResponse) SetBody(v *DeleteLifecycleRetrieveJobResponseBody) *DeleteLifecycleRetrieveJobResponse {
	s.Body = v
	return s
}

func (s *DeleteLifecycleRetrieveJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
