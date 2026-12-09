// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelCloneNamespaceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelCloneNamespaceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelCloneNamespaceResponse
	GetStatusCode() *int32
	SetBody(v *CancelCloneNamespaceResponseBody) *CancelCloneNamespaceResponse
	GetBody() *CancelCloneNamespaceResponseBody
}

type CancelCloneNamespaceResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelCloneNamespaceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelCloneNamespaceResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelCloneNamespaceResponse) GoString() string {
	return s.String()
}

func (s *CancelCloneNamespaceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelCloneNamespaceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelCloneNamespaceResponse) GetBody() *CancelCloneNamespaceResponseBody {
	return s.Body
}

func (s *CancelCloneNamespaceResponse) SetHeaders(v map[string]*string) *CancelCloneNamespaceResponse {
	s.Headers = v
	return s
}

func (s *CancelCloneNamespaceResponse) SetStatusCode(v int32) *CancelCloneNamespaceResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelCloneNamespaceResponse) SetBody(v *CancelCloneNamespaceResponseBody) *CancelCloneNamespaceResponse {
	s.Body = v
	return s
}

func (s *CancelCloneNamespaceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
