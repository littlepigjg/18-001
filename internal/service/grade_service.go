package service

import (
	"sort"
	"strings"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

// GradeService 自动判分业务逻辑。
type GradeService struct {
	store *store.Store
}

// NewGradeService 创建判分服务。
func NewGradeService(st *store.Store) *GradeService {
	return &GradeService{store: st}
}

// Grade 对已提交的考试记录进行判分。
func (s *GradeService) Grade(exam *model.Exam) error {
	paper, ok := s.store.Paper.Get(exam.PaperID)
	if !ok {
		return ErrPaperNotFound
	}
	questions := s.store.Question.GetByIDs(paperQuestionIDs(paper))

	qmap := make(map[string]*model.Question, len(questions))
	for _, q := range questions {
		qmap[q.ID] = q
	}
	scoreMap := make(map[string]int, len(paper.Questions))
	for _, item := range paper.Questions {
		scoreMap[item.QuestionID] = item.Score
	}

	total := 0
	correct := 0
	for _, ans := range exam.Answers {
		q, exists := qmap[ans.QuestionID]
		if !exists {
			continue
		}
		if compareAnswer(q, ans.Answer) {
			total += scoreMap[ans.QuestionID]
			correct++
		}
	}

	exam.Score = total
	exam.CorrectCount = correct
	exam.TotalScore = paper.TotalScore
	exam.Status = model.ExamGraded
	return nil
}

// compareAnswer 判断某题作答是否正确（多选排序后比较，避免顺序影响）。
// 当作答数量与标准答案数量不一致时直接判定为答错，避免索引越界。
func compareAnswer(q *model.Question, answer []string) bool {
	if len(answer) != len(q.Answer) {
		return false
	}
	a := append([]string(nil), answer...)
	b := append([]string(nil), q.Answer...)
	sort.Strings(a)
	sort.Strings(b)
	for i := 0; i < len(a); i++ {
		if strings.TrimSpace(a[i]) != strings.TrimSpace(b[i]) {
			return false
		}
	}
	return true
}

// paperQuestionIDs 返回试卷包含的题目 ID 列表。
func paperQuestionIDs(p *model.Paper) []string {
	ids := make([]string, 0, len(p.Questions))
	for _, item := range p.Questions {
		ids = append(ids, item.QuestionID)
	}
	return ids
}
