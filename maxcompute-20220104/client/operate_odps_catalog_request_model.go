// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateOdpsCatalogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *OperateOdpsCatalogRequest
	GetBody() *string
	SetHeaders(v map[string]*string) *OperateOdpsCatalogRequest
	GetHeaders() map[string]*string
	SetMethod(v string) *OperateOdpsCatalogRequest
	GetMethod() *string
	SetPathName(v string) *OperateOdpsCatalogRequest
	GetPathName() *string
	SetSearchParams(v map[string]*string) *OperateOdpsCatalogRequest
	GetSearchParams() map[string]*string
}

type OperateOdpsCatalogRequest struct {
	// The request body to forward to the catalog. If the target API operation accepts JSON, serialize the JSON object into a string. You can omit this parameter when querying the list of semantic models.
	//
	// example:
	//
	// {"description":"Sales analysis semantic model"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The additional request headers to forward to the catalog. The key is the header name and the value is the corresponding string.
	//
	// example:
	//
	// {"Accept":"application/json"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The HTTP method to forward to the catalog. Specify GET, POST, PUT, DELETE, or PATCH based on the target API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// GET
	Method *string `json:"method,omitempty" xml:"method,omitempty"`
	// The path of the target catalog API operation, which starts with /api/catalog/v1alpha/. Place query parameters in searchParams.
	//
	// This parameter is required.
	//
	// example:
	//
	// /api/catalog/v1alpha/namespaces/1234567890123456/semanticSpecs
	PathName *string `json:"pathName,omitempty" xml:"pathName,omitempty"`
	// The query parameters to forward to the catalog. The key is the parameter name and the value is passed as a string, such as setting pageSize to "20".
	//
	// example:
	//
	// {"pageSize":"20"}
	SearchParams map[string]*string `json:"searchParams,omitempty" xml:"searchParams,omitempty"`
}

func (s OperateOdpsCatalogRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateOdpsCatalogRequest) GoString() string {
	return s.String()
}

func (s *OperateOdpsCatalogRequest) GetBody() *string {
	return s.Body
}

func (s *OperateOdpsCatalogRequest) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OperateOdpsCatalogRequest) GetMethod() *string {
	return s.Method
}

func (s *OperateOdpsCatalogRequest) GetPathName() *string {
	return s.PathName
}

func (s *OperateOdpsCatalogRequest) GetSearchParams() map[string]*string {
	return s.SearchParams
}

func (s *OperateOdpsCatalogRequest) SetBody(v string) *OperateOdpsCatalogRequest {
	s.Body = &v
	return s
}

func (s *OperateOdpsCatalogRequest) SetHeaders(v map[string]*string) *OperateOdpsCatalogRequest {
	s.Headers = v
	return s
}

func (s *OperateOdpsCatalogRequest) SetMethod(v string) *OperateOdpsCatalogRequest {
	s.Method = &v
	return s
}

func (s *OperateOdpsCatalogRequest) SetPathName(v string) *OperateOdpsCatalogRequest {
	s.PathName = &v
	return s
}

func (s *OperateOdpsCatalogRequest) SetSearchParams(v map[string]*string) *OperateOdpsCatalogRequest {
	s.SearchParams = v
	return s
}

func (s *OperateOdpsCatalogRequest) Validate() error {
	return dara.Validate(s)
}
