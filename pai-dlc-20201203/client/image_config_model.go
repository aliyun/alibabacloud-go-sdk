// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAuth(v string) *ImageConfig
	GetAuth() *string
	SetDockerRegistry(v string) *ImageConfig
	GetDockerRegistry() *string
	SetImagePullPolicy(v string) *ImageConfig
	GetImagePullPolicy() *string
	SetPassword(v string) *ImageConfig
	GetPassword() *string
	SetUsername(v string) *ImageConfig
	GetUsername() *string
}

type ImageConfig struct {
	// The image repository authentication information.
	//
	// example:
	//
	// YWxpeXVuMUBhbGl5dW4uY29tOnBhJnNzOndvci5k==
	Auth *string `json:"Auth,omitempty" xml:"Auth,omitempty"`
	// The image repository address.
	//
	// example:
	//
	// docker****registry.com
	DockerRegistry *string `json:"DockerRegistry,omitempty" xml:"DockerRegistry,omitempty"`
	// The image pull policy for the main container. If not specified, the system default policy (usually Always) is used. Valid values: Always, Never, IfNotPresent.
	//
	// example:
	//
	// Always
	ImagePullPolicy *string `json:"ImagePullPolicy,omitempty" xml:"ImagePullPolicy,omitempty"`
	// The image repository password.
	//
	// example:
	//
	// password
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The image repository username.
	//
	// example:
	//
	// username
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s ImageConfig) String() string {
	return dara.Prettify(s)
}

func (s ImageConfig) GoString() string {
	return s.String()
}

func (s *ImageConfig) GetAuth() *string {
	return s.Auth
}

func (s *ImageConfig) GetDockerRegistry() *string {
	return s.DockerRegistry
}

func (s *ImageConfig) GetImagePullPolicy() *string {
	return s.ImagePullPolicy
}

func (s *ImageConfig) GetPassword() *string {
	return s.Password
}

func (s *ImageConfig) GetUsername() *string {
	return s.Username
}

func (s *ImageConfig) SetAuth(v string) *ImageConfig {
	s.Auth = &v
	return s
}

func (s *ImageConfig) SetDockerRegistry(v string) *ImageConfig {
	s.DockerRegistry = &v
	return s
}

func (s *ImageConfig) SetImagePullPolicy(v string) *ImageConfig {
	s.ImagePullPolicy = &v
	return s
}

func (s *ImageConfig) SetPassword(v string) *ImageConfig {
	s.Password = &v
	return s
}

func (s *ImageConfig) SetUsername(v string) *ImageConfig {
	s.Username = &v
	return s
}

func (s *ImageConfig) Validate() error {
	return dara.Validate(s)
}
