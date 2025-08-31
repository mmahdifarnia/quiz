package convert

func ConvertHousesBSToPB(houses []uint8) []uint32 {
	housesPB := make([]uint32, len(houses))
	for i, house := range houses {
		housesPB[i] = uint32(house)
	}
	return housesPB
}
