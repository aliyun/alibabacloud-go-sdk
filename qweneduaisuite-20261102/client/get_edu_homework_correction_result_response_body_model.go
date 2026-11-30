// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEduHomeworkCorrectionResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetEduHomeworkCorrectionResultResponseBody
	GetCode() *string
	SetData(v *GetEduHomeworkCorrectionResultResponseBodyData) *GetEduHomeworkCorrectionResultResponseBody
	GetData() *GetEduHomeworkCorrectionResultResponseBodyData
	SetMessage(v string) *GetEduHomeworkCorrectionResultResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetEduHomeworkCorrectionResultResponseBody
	GetRequestId() *string
}

type GetEduHomeworkCorrectionResultResponseBody struct {
	// The result code. A value of SUCCESS indicates normal processing. A specific error code indicates a failure.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business data. This field is usually empty when the request fails.
	//
	// example:
	//
	// {
	//
	//   "requestId": "3f1c9a52-1e2b-4c77-9a30-8f2e1d4b0a11",
	//
	//   "code": "SUCCESS",
	//
	//   "message": "success",
	//
	//   "data": {
	//
	//     "taskId": "5a77ddee890c4f3abfe95319628d45f6",
	//
	//     "status": "running",
	//
	//     "dewarpUrl": "https://cdn.example.com/dewarp/0aa71449.jpg?Expires=1789999999&Signature=...",
	//
	//     "angle": 0,
	//
	//     "questionResults": [
	//
	//       {
	//
	//         "questionId": "bf880a1500573dc39d7ad16900e6008b",
	//
	//         "questionType": "Fill-in-the-blank question",
	//
	//         "questionContent": "Calculate and fill in the blanks: 350+1=( ), 2800+30=( ).",
	//
	//         "finish": true,
	//
	//         "questionPoints": [
	//
	//           [
	//
	//             { "x": 65, "y": 303 },
	//
	//             { "x": 464, "y": 304 },
	//
	//             { "x": 464, "y": 440 },
	//
	//             { "x": 64, "y": 440 }
	//
	//           ]
	//
	//         ],
	//
	//         "answerResults": [
	//
	//           {
	//
	//             "answerPoints": [
	//
	//               { "x": 300, "y": 330 },
	//
	//               { "x": 450, "y": 330 },
	//
	//               { "x": 450, "y": 400 },
	//
	//               { "x": 300, "y": 400 }
	//
	//             ],
	//
	//             "userAnswer": "351",
	//
	//             "standardAnswer": "351",
	//
	//             "checkResult": "true",
	//
	//             "checkPoint": { "x": 425, "y": 350 }
	//
	//           },
	//
	//           {
	//
	//             "answerPoints": [
	//
	//               { "x": 300, "y": 330 },
	//
	//               { "x": 450, "y": 330 },
	//
	//               { "x": 450, "y": 400 },
	//
	//               { "x": 300, "y": 400 }
	//
	//             ],
	//
	//             "userAnswer": "283",
	//
	//             "standardAnswer": "2830",
	//
	//             "checkResult": "false",
	//
	//             "checkPoint": { "x": 425, "y": 390 }
	//
	//           }
	//
	//         ],
	//
	//         "solution": "350+1=351; 2800+30=2830."
	//
	//       },
	//
	//       {
	//
	//         "questionId": "9f1cad5bc12b34a69eec437060235b35",
	//
	//         "finish": false,
	//
	//         "questionPoints": [
	//
	//           [
	//
	//             { "x": 66, "y": 740 },
	//
	//             { "x": 465, "y": 741 },
	//
	//             { "x": 465, "y": 870 },
	//
	//             { "x": 65, "y": 870 }
	//
	//           ]
	//
	//         ]
	//
	//       }
	//
	//     ]
	//
	//   }
	//
	// }
	Data *GetEduHomeworkCorrectionResultResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error message. A value of success indicates a successful request. An error description indicates a failed request.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID, which can be used for troubleshooting.
	//
	// example:
	//
	// 3f1c9a52-1e2b-4c77-9a30-8f2e1d4b0a11
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetEduHomeworkCorrectionResultResponseBody) GetData() *GetEduHomeworkCorrectionResultResponseBodyData {
	return s.Data
}

func (s *GetEduHomeworkCorrectionResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetEduHomeworkCorrectionResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEduHomeworkCorrectionResultResponseBody) SetCode(v string) *GetEduHomeworkCorrectionResultResponseBody {
	s.Code = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBody) SetData(v *GetEduHomeworkCorrectionResultResponseBodyData) *GetEduHomeworkCorrectionResultResponseBody {
	s.Data = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBody) SetMessage(v string) *GetEduHomeworkCorrectionResultResponseBody {
	s.Message = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBody) SetRequestId(v string) *GetEduHomeworkCorrectionResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEduHomeworkCorrectionResultResponseBodyData struct {
	// The image rotation angle in the clockwise direction, in degrees.
	//
	// example:
	//
	// 0
	Angle *int64 `json:"angle,omitempty" xml:"angle,omitempty"`
	// The URL of the corrected image, which serves as the baseline for all result coordinates. If dewarp is set to false, this may be the rotated original image.
	//
	// example:
	//
	// https://example.com/dewarp.jpg
	DewarpUrl *string `json:"dewarpUrl,omitempty" xml:"dewarpUrl,omitempty"`
	// The question recognition and grading results.
	QuestionResults []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults `json:"questionResults,omitempty" xml:"questionResults,omitempty" type:"Repeated"`
	// The task status. Valid values:
	//
	// - **running**: The task is running.
	//
	// - **success**: The task is successful.
	//
	// - **failed**: The task failed.
	//
	// example:
	//
	// running / success / failed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The unique identifier of the task.
	//
	// example:
	//
	// task-20261116-abc123
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The token usage, returned after the task is completed.
	Usage *GetEduHomeworkCorrectionResultResponseBodyDataUsage `json:"usage,omitempty" xml:"usage,omitempty" type:"Struct"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) GetAngle() *int64 {
	return s.Angle
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) GetDewarpUrl() *string {
	return s.DewarpUrl
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) GetQuestionResults() []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	return s.QuestionResults
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) GetUsage() *GetEduHomeworkCorrectionResultResponseBodyDataUsage {
	return s.Usage
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) SetAngle(v int64) *GetEduHomeworkCorrectionResultResponseBodyData {
	s.Angle = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) SetDewarpUrl(v string) *GetEduHomeworkCorrectionResultResponseBodyData {
	s.DewarpUrl = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) SetQuestionResults(v []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) *GetEduHomeworkCorrectionResultResponseBodyData {
	s.QuestionResults = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) SetStatus(v string) *GetEduHomeworkCorrectionResultResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) SetTaskId(v string) *GetEduHomeworkCorrectionResultResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) SetUsage(v *GetEduHomeworkCorrectionResultResponseBodyDataUsage) *GetEduHomeworkCorrectionResultResponseBodyData {
	s.Usage = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyData) Validate() error {
	if s.QuestionResults != nil {
		for _, item := range s.QuestionResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Usage != nil {
		if err := s.Usage.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults struct {
	// The answer points and grading results.
	AnswerResults []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults `json:"answerResults,omitempty" xml:"answerResults,omitempty" type:"Repeated"`
	// Specifies whether the task is completed. Valid values:
	//
	// - **true**: The task is completed.
	//
	// - **false**: The task is not completed.
	//
	// example:
	//
	// true
	Finish *bool `json:"finish,omitempty" xml:"finish,omitempty"`
	// The question content text, which can include LaTeX, line breaks, and whitespace.
	//
	// example:
	//
	// Calculate and fill in the blanks: 350+1=( ), 2800+30=( )
	QuestionContent *string `json:"questionContent,omitempty" xml:"questionContent,omitempty"`
	// The question ID.
	//
	// example:
	//
	// 9f1cad5bc12b34a69eec437060235b35
	QuestionId *string `json:"questionId,omitempty" xml:"questionId,omitempty"`
	// The coordinate group of the question area. It generally contains four vertex coordinates, arranged in the order of top-left, top-right, bottom-right, and bottom-left.
	//
	// example:
	//
	// [[{"x":65,"y":303},{"x":464,"y":304},{"x":464,"y":440},{"x":64,"y":440}]]
	QuestionPoints [][]*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints `json:"questionPoints,omitempty" xml:"questionPoints,omitempty" type:"Repeated"`
	// The question type.
	//
	// example:
	//
	// Multiple-choice question
	QuestionType *string `json:"questionType,omitempty" xml:"questionType,omitempty"`
	// The question analysis and solution.
	//
	// example:
	//
	// Question analysis and solution
	Solution *string `json:"solution,omitempty" xml:"solution,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetAnswerResults() []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults {
	return s.AnswerResults
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetFinish() *bool {
	return s.Finish
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetQuestionContent() *string {
	return s.QuestionContent
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetQuestionId() *string {
	return s.QuestionId
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetQuestionPoints() [][]*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints {
	return s.QuestionPoints
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetQuestionType() *string {
	return s.QuestionType
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) GetSolution() *string {
	return s.Solution
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetAnswerResults(v []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.AnswerResults = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetFinish(v bool) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.Finish = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetQuestionContent(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.QuestionContent = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetQuestionId(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.QuestionId = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetQuestionPoints(v [][]*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.QuestionPoints = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetQuestionType(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.QuestionType = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) SetSolution(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults {
	s.Solution = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResults) Validate() error {
	if s.AnswerResults != nil {
		for _, item := range s.AnswerResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults struct {
	// The coordinate group of the user answer area. It generally contains four vertex coordinates, arranged in the order of top-left, top-right, bottom-right, and bottom-left.
	//
	// example:
	//
	// [{"x":411,"y":257},{"x":572,"y":257},{"x":572,"y":293},{"x":411,"y":293}]
	AnswerPoints []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints `json:"answerPoints,omitempty" xml:"answerPoints,omitempty" type:"Repeated"`
	// The coordinates of the grading mark point.
	//
	// example:
	//
	// { "x": 316, "y": 267 }
	CheckPoint *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint `json:"checkPoint,omitempty" xml:"checkPoint,omitempty" type:"Struct"`
	// The grading result. Valid values:
	//
	// - **true**: Correct.
	//
	// - **false**: Incorrect.
	//
	// - **unknown**: Unable to determine.
	//
	// example:
	//
	// true
	CheckResult *string `json:"checkResult,omitempty" xml:"checkResult,omitempty"`
	// The ground truth.
	//
	// example:
	//
	// 120
	StandardAnswer *string `json:"standardAnswer,omitempty" xml:"standardAnswer,omitempty"`
	// The student answer.
	//
	// example:
	//
	// 980
	UserAnswer *string `json:"userAnswer,omitempty" xml:"userAnswer,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) GetAnswerPoints() []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints {
	return s.AnswerPoints
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) GetCheckPoint() *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint {
	return s.CheckPoint
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) GetCheckResult() *string {
	return s.CheckResult
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) GetStandardAnswer() *string {
	return s.StandardAnswer
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) GetUserAnswer() *string {
	return s.UserAnswer
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) SetAnswerPoints(v []*GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults {
	s.AnswerPoints = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) SetCheckPoint(v *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults {
	s.CheckPoint = v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) SetCheckResult(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults {
	s.CheckResult = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) SetStandardAnswer(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults {
	s.StandardAnswer = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) SetUserAnswer(v string) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults {
	s.UserAnswer = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResults) Validate() error {
	if s.AnswerPoints != nil {
		for _, item := range s.AnswerPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.CheckPoint != nil {
		if err := s.CheckPoint.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints struct {
	// The X-axis coordinate value.
	//
	// example:
	//
	// 120
	X *int64 `json:"x,omitempty" xml:"x,omitempty"`
	// The Y-axis coordinate value.
	//
	// example:
	//
	// 980
	Y *int64 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) GetX() *int64 {
	return s.X
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) GetY() *int64 {
	return s.Y
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) SetX(v int64) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints {
	s.X = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) SetY(v int64) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints {
	s.Y = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsAnswerPoints) Validate() error {
	return dara.Validate(s)
}

type GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint struct {
	// The X-axis coordinate value.
	//
	// example:
	//
	// 120
	X *int64 `json:"x,omitempty" xml:"x,omitempty"`
	// The Y-axis coordinate value.
	//
	// example:
	//
	// 980
	Y *int64 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) GetX() *int64 {
	return s.X
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) GetY() *int64 {
	return s.Y
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) SetX(v int64) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint {
	s.X = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) SetY(v int64) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint {
	s.Y = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsAnswerResultsCheckPoint) Validate() error {
	return dara.Validate(s)
}

type GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints struct {
	// The X-axis coordinate value.
	//
	// example:
	//
	// 120
	X *int64 `json:"x,omitempty" xml:"x,omitempty"`
	// The Y-axis coordinate value.
	//
	// example:
	//
	// 980
	Y *int64 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) GetX() *int64 {
	return s.X
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) GetY() *int64 {
	return s.Y
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) SetX(v int64) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints {
	s.X = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) SetY(v int64) *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints {
	s.Y = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataQuestionResultsQuestionPoints) Validate() error {
	return dara.Validate(s)
}

type GetEduHomeworkCorrectionResultResponseBodyDataUsage struct {
	// The number of output tokens.
	//
	// example:
	//
	// 1024
	CompletionTokens *int32 `json:"completionTokens,omitempty" xml:"completionTokens,omitempty"`
	// The number of input tokens.
	//
	// example:
	//
	// 1024
	PromptTokens *int32 `json:"promptTokens,omitempty" xml:"promptTokens,omitempty"`
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataUsage) String() string {
	return dara.Prettify(s)
}

func (s GetEduHomeworkCorrectionResultResponseBodyDataUsage) GoString() string {
	return s.String()
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataUsage) GetCompletionTokens() *int32 {
	return s.CompletionTokens
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataUsage) GetPromptTokens() *int32 {
	return s.PromptTokens
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataUsage) SetCompletionTokens(v int32) *GetEduHomeworkCorrectionResultResponseBodyDataUsage {
	s.CompletionTokens = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataUsage) SetPromptTokens(v int32) *GetEduHomeworkCorrectionResultResponseBodyDataUsage {
	s.PromptTokens = &v
	return s
}

func (s *GetEduHomeworkCorrectionResultResponseBodyDataUsage) Validate() error {
	return dara.Validate(s)
}
