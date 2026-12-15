// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAnalyzedResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAnalyzedResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAnalyzedResourceResponse
	GetStatusCode() *int32
	SetBody(v *GetAnalyzedResourceResponseBody) *GetAnalyzedResourceResponse
	GetBody() *GetAnalyzedResourceResponseBody
}

type GetAnalyzedResourceResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAnalyzedResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAnalyzedResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzedResourceResponse) GoString() string {
	return s.String()
}

func (s *GetAnalyzedResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAnalyzedResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAnalyzedResourceResponse) GetBody() *GetAnalyzedResourceResponseBody {
	return s.Body
}

func (s *GetAnalyzedResourceResponse) SetHeaders(v map[string]*string) *GetAnalyzedResourceResponse {
	s.Headers = v
	return s
}

func (s *GetAnalyzedResourceResponse) SetStatusCode(v int32) *GetAnalyzedResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAnalyzedResourceResponse) SetBody(v *GetAnalyzedResourceResponseBody) *GetAnalyzedResourceResponse {
	s.Body = v
	return s
}

func (s *GetAnalyzedResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
