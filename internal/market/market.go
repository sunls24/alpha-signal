package market

type Market string

const (
	CN Market = "CN"
	HK Market = "HK"
)

func (m Market) Valid() bool {
	switch m {
	case CN, HK:
		return true
	default:
		return false
	}
}
