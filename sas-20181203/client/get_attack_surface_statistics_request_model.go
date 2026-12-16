// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackSurfaceStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetAttackSurfaceStatisticsRequest
	GetLang() *string
	SetScene(v []*string) *GetAttackSurfaceStatisticsRequest
	GetScene() []*string
}

type GetAttackSurfaceStatisticsRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The list of statistical scenarios.
	//
	// This parameter is required.
	Scene []*string `json:"Scene,omitempty" xml:"Scene,omitempty" type:"Repeated"`
}

func (s GetAttackSurfaceStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackSurfaceStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetAttackSurfaceStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAttackSurfaceStatisticsRequest) GetScene() []*string {
	return s.Scene
}

func (s *GetAttackSurfaceStatisticsRequest) SetLang(v string) *GetAttackSurfaceStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *GetAttackSurfaceStatisticsRequest) SetScene(v []*string) *GetAttackSurfaceStatisticsRequest {
	s.Scene = v
	return s
}

func (s *GetAttackSurfaceStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
