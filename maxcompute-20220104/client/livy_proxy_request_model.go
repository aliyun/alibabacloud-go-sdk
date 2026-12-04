// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLivyProxyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *LivyProxyRequest
	GetBody() *string
	SetHeaders(v map[string]*string) *LivyProxyRequest
	GetHeaders() map[string]*string
	SetMethod(v string) *LivyProxyRequest
	GetMethod() *string
	SetUri(v string) *LivyProxyRequest
	GetUri() *string
}

type LivyProxyRequest struct {
	// The request body to forward, encoded in Base64. Omit this parameter if there is no request body.
	//
	// example:
	//
	// eyJraW5kIjoicHlzcGFyayJ9
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The HTTP request headers to forward to the Livy server.
	//
	// example:
	//
	// {"Accept":"application/json"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The HTTP method to forward, such as GET, POST, or DELETE.
	//
	// example:
	//
	// POST
	Method *string `json:"method,omitempty" xml:"method,omitempty"`
	// The relative path to forward to the Livy server, which can include query parameters.
	//
	// example:
	//
	// /sessions
	Uri *string `json:"uri,omitempty" xml:"uri,omitempty"`
}

func (s LivyProxyRequest) String() string {
	return dara.Prettify(s)
}

func (s LivyProxyRequest) GoString() string {
	return s.String()
}

func (s *LivyProxyRequest) GetBody() *string {
	return s.Body
}

func (s *LivyProxyRequest) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LivyProxyRequest) GetMethod() *string {
	return s.Method
}

func (s *LivyProxyRequest) GetUri() *string {
	return s.Uri
}

func (s *LivyProxyRequest) SetBody(v string) *LivyProxyRequest {
	s.Body = &v
	return s
}

func (s *LivyProxyRequest) SetHeaders(v map[string]*string) *LivyProxyRequest {
	s.Headers = v
	return s
}

func (s *LivyProxyRequest) SetMethod(v string) *LivyProxyRequest {
	s.Method = &v
	return s
}

func (s *LivyProxyRequest) SetUri(v string) *LivyProxyRequest {
	s.Uri = &v
	return s
}

func (s *LivyProxyRequest) Validate() error {
	return dara.Validate(s)
}
