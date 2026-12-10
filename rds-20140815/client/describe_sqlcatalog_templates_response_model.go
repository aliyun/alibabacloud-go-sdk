// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLCatalogTemplatesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSQLCatalogTemplatesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSQLCatalogTemplatesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSQLCatalogTemplatesResponseBody) *DescribeSQLCatalogTemplatesResponse
	GetBody() *DescribeSQLCatalogTemplatesResponseBody
}

type DescribeSQLCatalogTemplatesResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSQLCatalogTemplatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSQLCatalogTemplatesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponse) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSQLCatalogTemplatesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSQLCatalogTemplatesResponse) GetBody() *DescribeSQLCatalogTemplatesResponseBody {
	return s.Body
}

func (s *DescribeSQLCatalogTemplatesResponse) SetHeaders(v map[string]*string) *DescribeSQLCatalogTemplatesResponse {
	s.Headers = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponse) SetStatusCode(v int32) *DescribeSQLCatalogTemplatesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponse) SetBody(v *DescribeSQLCatalogTemplatesResponseBody) *DescribeSQLCatalogTemplatesResponse {
	s.Body = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
