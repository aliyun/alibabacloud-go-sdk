// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLCatalogTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSQLCatalogTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSQLCatalogTemplateResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSQLCatalogTemplateResponseBody) *DescribeSQLCatalogTemplateResponse
	GetBody() *DescribeSQLCatalogTemplateResponseBody
}

type DescribeSQLCatalogTemplateResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSQLCatalogTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSQLCatalogTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplateResponse) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSQLCatalogTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSQLCatalogTemplateResponse) GetBody() *DescribeSQLCatalogTemplateResponseBody {
	return s.Body
}

func (s *DescribeSQLCatalogTemplateResponse) SetHeaders(v map[string]*string) *DescribeSQLCatalogTemplateResponse {
	s.Headers = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponse) SetStatusCode(v int32) *DescribeSQLCatalogTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponse) SetBody(v *DescribeSQLCatalogTemplateResponseBody) *DescribeSQLCatalogTemplateResponse {
	s.Body = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
