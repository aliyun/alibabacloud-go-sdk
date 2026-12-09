// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneNamespaceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CloneNamespaceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CloneNamespaceResponse
	GetStatusCode() *int32
	SetBody(v *CloneNamespaceResponseBody) *CloneNamespaceResponse
	GetBody() *CloneNamespaceResponseBody
}

type CloneNamespaceResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CloneNamespaceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CloneNamespaceResponse) String() string {
	return dara.Prettify(s)
}

func (s CloneNamespaceResponse) GoString() string {
	return s.String()
}

func (s *CloneNamespaceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CloneNamespaceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CloneNamespaceResponse) GetBody() *CloneNamespaceResponseBody {
	return s.Body
}

func (s *CloneNamespaceResponse) SetHeaders(v map[string]*string) *CloneNamespaceResponse {
	s.Headers = v
	return s
}

func (s *CloneNamespaceResponse) SetStatusCode(v int32) *CloneNamespaceResponse {
	s.StatusCode = &v
	return s
}

func (s *CloneNamespaceResponse) SetBody(v *CloneNamespaceResponseBody) *CloneNamespaceResponse {
	s.Body = v
	return s
}

func (s *CloneNamespaceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
