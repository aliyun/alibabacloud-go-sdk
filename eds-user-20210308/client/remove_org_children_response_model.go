// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveOrgChildrenResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveOrgChildrenResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveOrgChildrenResponse
	GetStatusCode() *int32
	SetBody(v *RemoveOrgChildrenResponseBody) *RemoveOrgChildrenResponse
	GetBody() *RemoveOrgChildrenResponseBody
}

type RemoveOrgChildrenResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveOrgChildrenResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveOrgChildrenResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveOrgChildrenResponse) GoString() string {
	return s.String()
}

func (s *RemoveOrgChildrenResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveOrgChildrenResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveOrgChildrenResponse) GetBody() *RemoveOrgChildrenResponseBody {
	return s.Body
}

func (s *RemoveOrgChildrenResponse) SetHeaders(v map[string]*string) *RemoveOrgChildrenResponse {
	s.Headers = v
	return s
}

func (s *RemoveOrgChildrenResponse) SetStatusCode(v int32) *RemoveOrgChildrenResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveOrgChildrenResponse) SetBody(v *RemoveOrgChildrenResponseBody) *RemoveOrgChildrenResponse {
	s.Body = v
	return s
}

func (s *RemoveOrgChildrenResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
