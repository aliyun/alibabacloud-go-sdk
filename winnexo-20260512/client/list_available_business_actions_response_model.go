// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableBusinessActionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAvailableBusinessActionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAvailableBusinessActionsResponse
	GetStatusCode() *int32
	SetBody(v *ListAvailableBusinessActionsResponseBody) *ListAvailableBusinessActionsResponse
	GetBody() *ListAvailableBusinessActionsResponseBody
}

type ListAvailableBusinessActionsResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAvailableBusinessActionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAvailableBusinessActionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsResponse) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAvailableBusinessActionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAvailableBusinessActionsResponse) GetBody() *ListAvailableBusinessActionsResponseBody {
	return s.Body
}

func (s *ListAvailableBusinessActionsResponse) SetHeaders(v map[string]*string) *ListAvailableBusinessActionsResponse {
	s.Headers = v
	return s
}

func (s *ListAvailableBusinessActionsResponse) SetStatusCode(v int32) *ListAvailableBusinessActionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAvailableBusinessActionsResponse) SetBody(v *ListAvailableBusinessActionsResponseBody) *ListAvailableBusinessActionsResponse {
	s.Body = v
	return s
}

func (s *ListAvailableBusinessActionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
