// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainNamesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomainNames(v []*string) *DescribeDomainNamesResponseBody
	GetDomainNames() []*string
	SetRequestId(v string) *DescribeDomainNamesResponseBody
	GetRequestId() *string
}

type DescribeDomainNamesResponseBody struct {
	// The list of added domain names.
	DomainNames []*string `json:"DomainNames,omitempty" xml:"DomainNames,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeDomainNamesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainNamesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainNamesResponseBody) GetDomainNames() []*string {
	return s.DomainNames
}

func (s *DescribeDomainNamesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainNamesResponseBody) SetDomainNames(v []*string) *DescribeDomainNamesResponseBody {
	s.DomainNames = v
	return s
}

func (s *DescribeDomainNamesResponseBody) SetRequestId(v string) *DescribeDomainNamesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainNamesResponseBody) Validate() error {
	return dara.Validate(s)
}
