// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelSaseTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelSaseTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelSaseTasksResponse
	GetStatusCode() *int32
	SetBody(v *CancelSaseTasksResponseBody) *CancelSaseTasksResponse
	GetBody() *CancelSaseTasksResponseBody
}

type CancelSaseTasksResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelSaseTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelSaseTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelSaseTasksResponse) GoString() string {
	return s.String()
}

func (s *CancelSaseTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelSaseTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelSaseTasksResponse) GetBody() *CancelSaseTasksResponseBody {
	return s.Body
}

func (s *CancelSaseTasksResponse) SetHeaders(v map[string]*string) *CancelSaseTasksResponse {
	s.Headers = v
	return s
}

func (s *CancelSaseTasksResponse) SetStatusCode(v int32) *CancelSaseTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelSaseTasksResponse) SetBody(v *CancelSaseTasksResponseBody) *CancelSaseTasksResponse {
	s.Body = v
	return s
}

func (s *CancelSaseTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
