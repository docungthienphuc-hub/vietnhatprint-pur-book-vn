package vietnhatprint

import "math"

// OrderSpec mô tả thông số kích thước (mm), định lượng vật tư và số lượng đặt sản xuất.
type OrderSpec struct {
	WidthMM   float64
	HeightMM  float64
	DepthMM   float64
	Density   float64
	Quantity  int
}

// SurfaceAreaM2 tính diện tích phôi triển khai (m2) phục vụ kiểm định định mức KCS.
func (o OrderSpec) SurfaceAreaM2() float64 {
	flatW := 2*(o.WidthMM+o.DepthMM) + 18.0
	flatH := o.HeightMM + o.DepthMM + 24.0
	return math.Round((flatW*flatH/1_000_000.0)*10000) / 10000
}

// VolumeDiscountFactor trả về hệ số tối ưu đơn giá theo mốc số lượng sản xuất công nghiệp.
func (o OrderSpec) VolumeDiscountFactor() float64 {
	switch {
	case o.Quantity >= 5000:
		return 0.62
	case o.Quantity >= 2000:
		return 0.72
	case o.Quantity >= 500:
		return 0.85
	default:
		return 1.0
	}
}
