// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCredential interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *Credential
	GetAccessId() *string
	SetDir(v string) *Credential
	GetDir() *string
	SetExpire(v string) *Credential
	GetExpire() *string
	SetHost(v string) *Credential
	GetHost() *string
	SetPolicy(v string) *Credential
	GetPolicy() *string
	SetSecurityToken(v string) *Credential
	GetSecurityToken() *string
	SetSignature(v string) *Credential
	GetSignature() *string
}

type Credential struct {
	// sts ak
	//
	// This parameter is required.
	//
	// example:
	//
	// STS.NTdbdgE5****
	AccessId *string `json:"accessId,omitempty" xml:"accessId,omitempty"`
	// The OSS path.
	//
	// This parameter is required.
	//
	// example:
	//
	// uploads/spark/
	Dir *string `json:"dir,omitempty" xml:"dir,omitempty"`
	// The timeout period.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1893456000000
	Expire *string `json:"expire,omitempty" xml:"expire,omitempty"`
	// The OSS domain name.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-bucket.oss-cn-hangzhou.aliyuncs.com
	Host *string `json:"host,omitempty" xml:"host,omitempty"`
	// The OSS access policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// eyJleHBpcmF0aW9uIjoiMjAzMC0wMS0wMVQwMDowMDowMFoiLCJjb25kaXRpb25zIjpbWyJzdGFydHMtd2l0aCIsIiRrZXkiLCJ1cGxvYWRzL3NwYXJrLyJdXX0=
	Policy *string `json:"policy,omitempty" xml:"policy,omitempty"`
	// sts token
	//
	// This parameter is required.
	//
	// example:
	//
	// CAIS7AF1q6Ft5B2y****
	SecurityToken *string `json:"securityToken,omitempty" xml:"securityToken,omitempty"`
	// The OSS access signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// d6Hf7Gq4WnE2****
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
}

func (s Credential) String() string {
	return dara.Prettify(s)
}

func (s Credential) GoString() string {
	return s.String()
}

func (s *Credential) GetAccessId() *string {
	return s.AccessId
}

func (s *Credential) GetDir() *string {
	return s.Dir
}

func (s *Credential) GetExpire() *string {
	return s.Expire
}

func (s *Credential) GetHost() *string {
	return s.Host
}

func (s *Credential) GetPolicy() *string {
	return s.Policy
}

func (s *Credential) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *Credential) GetSignature() *string {
	return s.Signature
}

func (s *Credential) SetAccessId(v string) *Credential {
	s.AccessId = &v
	return s
}

func (s *Credential) SetDir(v string) *Credential {
	s.Dir = &v
	return s
}

func (s *Credential) SetExpire(v string) *Credential {
	s.Expire = &v
	return s
}

func (s *Credential) SetHost(v string) *Credential {
	s.Host = &v
	return s
}

func (s *Credential) SetPolicy(v string) *Credential {
	s.Policy = &v
	return s
}

func (s *Credential) SetSecurityToken(v string) *Credential {
	s.SecurityToken = &v
	return s
}

func (s *Credential) SetSignature(v string) *Credential {
	s.Signature = &v
	return s
}

func (s *Credential) Validate() error {
	return dara.Validate(s)
}
