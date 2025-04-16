package strand

var nukleotideProject = map[rune]rune{
	'G': 'C',
	'C': 'G',
	'T': 'A',
	'A': 'U',
}

func ToRNA(dna string) string {
	res := []rune{}

	for _, rune := range dna {
		res = append(res, nukleotideProject[rune])
	}

	return string(res)
}
