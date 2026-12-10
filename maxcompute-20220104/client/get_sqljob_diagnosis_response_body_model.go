// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSQLJobDiagnosisResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetSQLJobDiagnosisResponseBodyData) *GetSQLJobDiagnosisResponseBody
	GetData() *GetSQLJobDiagnosisResponseBodyData
	SetErrorCode(v string) *GetSQLJobDiagnosisResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetSQLJobDiagnosisResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetSQLJobDiagnosisResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetSQLJobDiagnosisResponseBody
	GetRequestId() *string
}

type GetSQLJobDiagnosisResponseBody struct {
	// The diagnostic results of the SQL job.
	Data *GetSQLJobDiagnosisResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is empty if the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the request is successful.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetSQLJobDiagnosisResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSQLJobDiagnosisResponseBody) GoString() string {
	return s.String()
}

func (s *GetSQLJobDiagnosisResponseBody) GetData() *GetSQLJobDiagnosisResponseBodyData {
	return s.Data
}

func (s *GetSQLJobDiagnosisResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetSQLJobDiagnosisResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetSQLJobDiagnosisResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetSQLJobDiagnosisResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSQLJobDiagnosisResponseBody) SetData(v *GetSQLJobDiagnosisResponseBodyData) *GetSQLJobDiagnosisResponseBody {
	s.Data = v
	return s
}

func (s *GetSQLJobDiagnosisResponseBody) SetErrorCode(v string) *GetSQLJobDiagnosisResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBody) SetErrorMsg(v string) *GetSQLJobDiagnosisResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBody) SetHttpCode(v int32) *GetSQLJobDiagnosisResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBody) SetRequestId(v string) *GetSQLJobDiagnosisResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSQLJobDiagnosisResponseBodyData struct {
	// The ID of the diagnosed job instance.
	//
	// example:
	//
	// 20250101000000000g0000000001
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The real-time diagnostic task ID.
	//
	// example:
	//
	// 5f6db3ed-0331-30a1-b657-b64621d1eb15
	JobInsightId *string `json:"jobInsightId,omitempty" xml:"jobInsightId,omitempty"`
	// The name of the project to which the diagnosed job belongs.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The list of results for job diagnostic scenarios.
	//
	// example:
	//
	// []
	SceneResults []*GetSQLJobDiagnosisResponseBodyDataSceneResults `json:"sceneResults,omitempty" xml:"sceneResults,omitempty" type:"Repeated"`
}

func (s GetSQLJobDiagnosisResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSQLJobDiagnosisResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSQLJobDiagnosisResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetSQLJobDiagnosisResponseBodyData) GetJobInsightId() *string {
	return s.JobInsightId
}

func (s *GetSQLJobDiagnosisResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetSQLJobDiagnosisResponseBodyData) GetSceneResults() []*GetSQLJobDiagnosisResponseBodyDataSceneResults {
	return s.SceneResults
}

func (s *GetSQLJobDiagnosisResponseBodyData) SetInstanceId(v string) *GetSQLJobDiagnosisResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyData) SetJobInsightId(v string) *GetSQLJobDiagnosisResponseBodyData {
	s.JobInsightId = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyData) SetProjectName(v string) *GetSQLJobDiagnosisResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyData) SetSceneResults(v []*GetSQLJobDiagnosisResponseBodyDataSceneResults) *GetSQLJobDiagnosisResponseBodyData {
	s.SceneResults = v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyData) Validate() error {
	if s.SceneResults != nil {
		for _, item := range s.SceneResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSQLJobDiagnosisResponseBodyDataSceneResults struct {
	// The detailed diagnostic description for the current scenario.
	//
	// example:
	//
	// The column example_column cannot be parsed. Check whether the column exists and whether the column name in the query statement is correct
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The parameters of the diagnostic scenario. The key is the parameter name of the description template, and the value is the text used for display.
	//
	// example:
	//
	// {}
	Params map[string]*string `json:"params,omitempty" xml:"params,omitempty"`
	// The display name of the diagnostic scenario.
	//
	// example:
	//
	// Syntax parsing exception
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// The identifier of the job diagnostic scenario.
	//
	// example:
	//
	// SemanticAnalysisException
	SceneTag *string `json:"sceneTag,omitempty" xml:"sceneTag,omitempty"`
	// The summary of the diagnostic results for the current scenario.
	//
	// example:
	//
	// ODPS-0130071: Semantic analysis exception - column example_column cannot be resolved
	Summary *string `json:"summary,omitempty" xml:"summary,omitempty"`
	// The type of the diagnostic scenario, such as WARNING or ERROR.
	//
	// example:
	//
	// WARNING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetSQLJobDiagnosisResponseBodyDataSceneResults) String() string {
	return dara.Prettify(s)
}

func (s GetSQLJobDiagnosisResponseBodyDataSceneResults) GoString() string {
	return s.String()
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) GetDescription() *string {
	return s.Description
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) GetParams() map[string]*string {
	return s.Params
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) GetScene() *string {
	return s.Scene
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) GetSceneTag() *string {
	return s.SceneTag
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) GetSummary() *string {
	return s.Summary
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) GetType() *string {
	return s.Type
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) SetDescription(v string) *GetSQLJobDiagnosisResponseBodyDataSceneResults {
	s.Description = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) SetParams(v map[string]*string) *GetSQLJobDiagnosisResponseBodyDataSceneResults {
	s.Params = v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) SetScene(v string) *GetSQLJobDiagnosisResponseBodyDataSceneResults {
	s.Scene = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) SetSceneTag(v string) *GetSQLJobDiagnosisResponseBodyDataSceneResults {
	s.SceneTag = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) SetSummary(v string) *GetSQLJobDiagnosisResponseBodyDataSceneResults {
	s.Summary = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) SetType(v string) *GetSQLJobDiagnosisResponseBodyDataSceneResults {
	s.Type = &v
	return s
}

func (s *GetSQLJobDiagnosisResponseBodyDataSceneResults) Validate() error {
	return dara.Validate(s)
}
