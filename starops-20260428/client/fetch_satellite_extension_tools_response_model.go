// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchSatelliteExtensionToolsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FetchSatelliteExtensionToolsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FetchSatelliteExtensionToolsResponse
	GetStatusCode() *int32
	SetBody(v *FetchSatelliteExtensionToolsResponseBody) *FetchSatelliteExtensionToolsResponse
	GetBody() *FetchSatelliteExtensionToolsResponseBody
}

type FetchSatelliteExtensionToolsResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FetchSatelliteExtensionToolsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FetchSatelliteExtensionToolsResponse) String() string {
	return dara.Prettify(s)
}

func (s FetchSatelliteExtensionToolsResponse) GoString() string {
	return s.String()
}

func (s *FetchSatelliteExtensionToolsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FetchSatelliteExtensionToolsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FetchSatelliteExtensionToolsResponse) GetBody() *FetchSatelliteExtensionToolsResponseBody {
	return s.Body
}

func (s *FetchSatelliteExtensionToolsResponse) SetHeaders(v map[string]*string) *FetchSatelliteExtensionToolsResponse {
	s.Headers = v
	return s
}

func (s *FetchSatelliteExtensionToolsResponse) SetStatusCode(v int32) *FetchSatelliteExtensionToolsResponse {
	s.StatusCode = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponse) SetBody(v *FetchSatelliteExtensionToolsResponseBody) *FetchSatelliteExtensionToolsResponse {
	s.Body = v
	return s
}

func (s *FetchSatelliteExtensionToolsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
