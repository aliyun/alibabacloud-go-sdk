// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBinarySecurityPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBinarySecurityPolicy(v *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) *DescribeBinarySecurityPolicyResponseBody
	GetBinarySecurityPolicy() *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy
	SetRequestId(v string) *DescribeBinarySecurityPolicyResponseBody
	GetRequestId() *string
}

type DescribeBinarySecurityPolicyResponseBody struct {
	BinarySecurityPolicy *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy `json:"BinarySecurityPolicy,omitempty" xml:"BinarySecurityPolicy,omitempty" type:"Struct"`
	RequestId            *string                                                       `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeBinarySecurityPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeBinarySecurityPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeBinarySecurityPolicyResponseBody) GetBinarySecurityPolicy() *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy {
	return s.BinarySecurityPolicy
}

func (s *DescribeBinarySecurityPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeBinarySecurityPolicyResponseBody) SetBinarySecurityPolicy(v *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) *DescribeBinarySecurityPolicyResponseBody {
	s.BinarySecurityPolicy = v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBody) SetRequestId(v string) *DescribeBinarySecurityPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBody) Validate() error {
	if s.BinarySecurityPolicy != nil {
		if err := s.BinarySecurityPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy struct {
	Name       *string                `json:"Name,omitempty" xml:"Name,omitempty"`
	Namespaces []*string              `json:"Namespaces,omitempty" xml:"Namespaces,omitempty" type:"Repeated"`
	Policy     map[string]interface{} `json:"Policy,omitempty" xml:"Policy,omitempty"`
	Remark     *string                `json:"Remark,omitempty" xml:"Remark,omitempty"`
	Status     *string                `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) String() string {
	return dara.Prettify(s)
}

func (s DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) GoString() string {
	return s.String()
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) GetName() *string {
	return s.Name
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) GetNamespaces() []*string {
	return s.Namespaces
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) GetPolicy() map[string]interface{} {
	return s.Policy
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) GetRemark() *string {
	return s.Remark
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) GetStatus() *string {
	return s.Status
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) SetName(v string) *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy {
	s.Name = &v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) SetNamespaces(v []*string) *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy {
	s.Namespaces = v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) SetPolicy(v map[string]interface{}) *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy {
	s.Policy = v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) SetRemark(v string) *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy {
	s.Remark = &v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) SetStatus(v string) *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy {
	s.Status = &v
	return s
}

func (s *DescribeBinarySecurityPolicyResponseBodyBinarySecurityPolicy) Validate() error {
	return dara.Validate(s)
}
