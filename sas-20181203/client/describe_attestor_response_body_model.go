// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAttestorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttestor(v *DescribeAttestorResponseBodyAttestor) *DescribeAttestorResponseBody
	GetAttestor() *DescribeAttestorResponseBodyAttestor
	SetRequestId(v string) *DescribeAttestorResponseBody
	GetRequestId() *string
}

type DescribeAttestorResponseBody struct {
	Attestor  *DescribeAttestorResponseBodyAttestor `json:"Attestor,omitempty" xml:"Attestor,omitempty" type:"Struct"`
	RequestId *string                               `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeAttestorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttestorResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAttestorResponseBody) GetAttestor() *DescribeAttestorResponseBodyAttestor {
	return s.Attestor
}

func (s *DescribeAttestorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAttestorResponseBody) SetAttestor(v *DescribeAttestorResponseBodyAttestor) *DescribeAttestorResponseBody {
	s.Attestor = v
	return s
}

func (s *DescribeAttestorResponseBody) SetRequestId(v string) *DescribeAttestorResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAttestorResponseBody) Validate() error {
	if s.Attestor != nil {
		if err := s.Attestor.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeAttestorResponseBodyAttestor struct {
	KeyId        *string `json:"KeyId,omitempty" xml:"KeyId,omitempty"`
	KeyRegionId  *string `json:"KeyRegionId,omitempty" xml:"KeyRegionId,omitempty"`
	KeyVersionId *string `json:"KeyVersionId,omitempty" xml:"KeyVersionId,omitempty"`
	Name         *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Remark       *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
}

func (s DescribeAttestorResponseBodyAttestor) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttestorResponseBodyAttestor) GoString() string {
	return s.String()
}

func (s *DescribeAttestorResponseBodyAttestor) GetKeyId() *string {
	return s.KeyId
}

func (s *DescribeAttestorResponseBodyAttestor) GetKeyRegionId() *string {
	return s.KeyRegionId
}

func (s *DescribeAttestorResponseBodyAttestor) GetKeyVersionId() *string {
	return s.KeyVersionId
}

func (s *DescribeAttestorResponseBodyAttestor) GetName() *string {
	return s.Name
}

func (s *DescribeAttestorResponseBodyAttestor) GetRemark() *string {
	return s.Remark
}

func (s *DescribeAttestorResponseBodyAttestor) SetKeyId(v string) *DescribeAttestorResponseBodyAttestor {
	s.KeyId = &v
	return s
}

func (s *DescribeAttestorResponseBodyAttestor) SetKeyRegionId(v string) *DescribeAttestorResponseBodyAttestor {
	s.KeyRegionId = &v
	return s
}

func (s *DescribeAttestorResponseBodyAttestor) SetKeyVersionId(v string) *DescribeAttestorResponseBodyAttestor {
	s.KeyVersionId = &v
	return s
}

func (s *DescribeAttestorResponseBodyAttestor) SetName(v string) *DescribeAttestorResponseBodyAttestor {
	s.Name = &v
	return s
}

func (s *DescribeAttestorResponseBodyAttestor) SetRemark(v string) *DescribeAttestorResponseBodyAttestor {
	s.Remark = &v
	return s
}

func (s *DescribeAttestorResponseBodyAttestor) Validate() error {
	return dara.Validate(s)
}
