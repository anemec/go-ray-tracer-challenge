package geometry

type Matrix struct {
	m [][]float64
}

var Identity = NewMatrix([][]float64{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}})

func NewIdentity() *Matrix {
	return NewMatrix([][]float64{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}})
}

func NewMatrix(matrixValues [][]float64) *Matrix {
	return &Matrix{
		m: create(matrixValues),
	}
}

func create(matrixValues [][]float64) [][]float64 {
	if len(matrixValues) == 0 {
		panic("matrix must have at least one row")
	}
	expectedCols := len(matrixValues[0])
	if expectedCols == 0 {
		panic("matrix must have at least one column")
	}
	matrix := make([][]float64, len(matrixValues))
	for r, row := range matrixValues {
		if len(row) != expectedCols {
			panic("matrix rows must have consistent length")
		}
		matrix[r] = append([]float64(nil), row...)
	}
	return matrix
}

func (m *Matrix) At(row, col int) float64 {
	return m.m[row][col]
}

func (m *Matrix) Multiply(matrix *Matrix) *Matrix {
	rowsA, colsA := m.dims()
	rowsB, colsB := matrix.dims()
	if colsA != rowsB {
		panic("matrix multiply dimension mismatch")
	}

	matrixValues := make([][]float64, rowsA)
	for rIdx := 0; rIdx < rowsA; rIdx++ {
		newRow := make([]float64, colsB)
		for cIdx := 0; cIdx < colsB; cIdx++ {
			sum := 0.0
			for k := 0; k < colsA; k++ {
				sum += m.m[rIdx][k] * matrix.m[k][cIdx]
			}
			newRow[cIdx] = sum
		}
		matrixValues[rIdx] = newRow
	}
	return NewMatrix(matrixValues)
}

func (m *Matrix) MultiplyTuple(tuple Tuple) Tuple {
	rows, cols := m.dims()
	if rows != 4 || cols != 4 {
		panic("tuple multiplication requires a 4x4 matrix")
	}
	newTupleValues := [4]float64{}
	for rIdx := range m.m {
		newTupleValues[rIdx] =
			m.At(rIdx, 0)*tuple.X +
				m.At(rIdx, 1)*tuple.Y +
				m.At(rIdx, 2)*tuple.Z +
				m.At(rIdx, 3)*tuple.W
	}
	return Tuple{
		newTupleValues[0],
		newTupleValues[1],
		newTupleValues[2],
		newTupleValues[3],
	}
}

func (m *Matrix) Equal(m2 *Matrix) bool {
	if len(m.m) != len(m2.m) {
		return false
	}
	for i, row := range m.m {
		if len(row) != len(m2.m[i]) {
			return false
		}

		for j, val := range row {
			if !equal(m2.m[i][j], val) {
				return false
			}
		}
	}
	return true
}

func (m *Matrix) Transpose() *Matrix {
	rows, cols := m.dims()
	newMatrixValues := make([][]float64, cols)
	for i := 0; i < cols; i++ {
		newRow := make([]float64, rows)
		newMatrixValues[i] = newRow
	}

	for i, v := range m.m {
		for j, val := range v {
			newMatrixValues[j][i] = val
		}
	}
	return NewMatrix(newMatrixValues)
}

func (m *Matrix) dims() (rows, cols int) {
	if len(m.m) == 0 {
		panic("matrix must have at least one row")
	}
	cols = len(m.m[0])
	if cols == 0 {
		panic("matrix must have at least one column")
	}
	for i := 1; i < len(m.m); i++ {
		if len(m.m[i]) != cols {
			panic("matrix rows must have consistent length")
		}
	}
	return len(m.m), cols
}
