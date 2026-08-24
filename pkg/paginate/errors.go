package paginate

import "fmt"

type LimitExceeded struct {
	Current int
	Max     int
}

func (e LimitExceeded) Error() string {
	return fmt.Sprintf("Превышен лимит запрашиваемых объектов: запрошено/разрешено = %d/%d ", e.Current, e.Max)
}
