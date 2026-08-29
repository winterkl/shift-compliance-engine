package petition_exchange_shift_dto

import (
	"fmt"
	"iter"

	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

var petitionExportHeader = []string{"ID", "Проект", "Площадка", "Создано", "Смена для обмена", "Автор", "Статус", "Ответственный"}

type ExchangeShiftExport struct {
	ExchangeList []*petition_exchange_shift_entity.PetitionExchangeShift
}

func (exporter ExchangeShiftExport) GetFileName() string {
	return fmt.Sprintf("Заявки на обмен сменами-%s.xlsx", time_utils.NowTimeUTC().Format(time_utils.ShortDateTimeLayout))
}

func (exporter ExchangeShiftExport) GeIterator() iter.Seq2[int, []any] {

	return func(yield func(int, []any) bool) {
		for ix, exchange := range exporter.ExchangeList {

			petition := exchange.TakePetition()

			var performer string
			if petition.PerformerID != 0 {
				performer = petition.Performer.Fio
			}

			authorShift := exchange.GetAuthorExchangeShift()
			var project string
			if authorShift != nil {
				project = authorShift.Project.Title
			}

			row := []interface{}{
				petition.ID,
				project,
				exchange.Operator.Location.Title,
				petition.CreatedAt.Format("02.01.2006 15:04:23"),
				exchange.GetAuthorExchangeDay().GetRangeTitle(),
				petition.Author.Fio,
				petition.Status.Title,
				performer,
			}
			if !yield(ix, row) {
				return
			}
		}

	}
}
func (exporter ExchangeShiftExport) GetHeader() []string {

	return petitionExportHeader
}
func (exporter ExchangeShiftExport) GetColumnWidth() map[int]float64 {

	return map[int]float64{
		1: 10, // ID
		2: 60, // Проект
		3: 15, // Площадка
		4: 25, // Создано
		5: 30, // Смена для обмена
		6: 30, // Автор
		7: 15, // Статус
		8: 30, // Планировщик
	}
}
