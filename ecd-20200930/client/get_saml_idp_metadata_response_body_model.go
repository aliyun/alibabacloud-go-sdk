// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSamlIdpMetadataResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *GetSamlIdpMetadataResponseBody
	GetData() *string
	SetRequestId(v string) *GetSamlIdpMetadataResponseBody
	GetRequestId() *string
}

type GetSamlIdpMetadataResponseBody struct {
	// The queried SAML IdP metadata.
	//
	// example:
	//
	// &lt;EntityDescriptor ID********Descriptor&gt;
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The unique identifier of the API request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetSamlIdpMetadataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSamlIdpMetadataResponseBody) GoString() string {
	return s.String()
}

func (s *GetSamlIdpMetadataResponseBody) GetData() *string {
	return s.Data
}

func (s *GetSamlIdpMetadataResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSamlIdpMetadataResponseBody) SetData(v string) *GetSamlIdpMetadataResponseBody {
	s.Data = &v
	return s
}

func (s *GetSamlIdpMetadataResponseBody) SetRequestId(v string) *GetSamlIdpMetadataResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSamlIdpMetadataResponseBody) Validate() error {
	return dara.Validate(s)
}
