// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddManifestEditTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *AddManifestEditTemplateResponseBody
	GetRequestId() *string
	SetTemplateId(v string) *AddManifestEditTemplateResponseBody
	GetTemplateId() *string
}

type AddManifestEditTemplateResponseBody struct {
	// **The ID of the request.**
	//
	// example:
	//
	// 25818875-5F78-4AF6-D7393642CA58****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// **The ID of the new template.**
	//
	// example:
	//
	// 9c6581d59240de5e258ffa4c71a3e01b
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s AddManifestEditTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddManifestEditTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *AddManifestEditTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddManifestEditTemplateResponseBody) GetTemplateId() *string {
	return s.TemplateId
}

func (s *AddManifestEditTemplateResponseBody) SetRequestId(v string) *AddManifestEditTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddManifestEditTemplateResponseBody) SetTemplateId(v string) *AddManifestEditTemplateResponseBody {
	s.TemplateId = &v
	return s
}

func (s *AddManifestEditTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
