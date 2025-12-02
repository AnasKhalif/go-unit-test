package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{
			name:    "Anas",
			request: "Anas",
		},
		{
			name:    "Khalif",
			request: "Khalif",
		},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(bm.request)
			}
		})
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("Anas", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Anas")
		}
	})

	b.Run("Khalif", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Khalif")
		}
	})
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Anas")
	}
}

func TestTableHelloWorld(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Anas",
			request:  "Anas",
			expected: "Hello Anas",
		},
		{
			name:     "Khalif",
			request:  "Khalif",
			expected: "Hello Khalif",
		},
		{
			name:     "Muttaqien",
			request:  "Muttaqien",
			expected: "Hello Muttaqien",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestSubTest(t *testing.T) {
	t.Run("Anas", func(t *testing.T) {
		result := HelloWorld("Anas")
		require.Equal(t, "Hello Anas", result)
	})

	t.Run("Another", func(t *testing.T) {
		result := HelloWorld("Another")
		require.Equal(t, "Hello Another", result)
	})
}

func TestMain(m *testing.M) {
	// before
	fmt.Println("before unit test")
	m.Run()
	// after
	fmt.Println("after unit test")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Can not run on macOS")
	}
	result := HelloWorld("Anas")
	require.Equal(t, "Hello Anas", result, "Result must be 'Hello Anas'")
}

func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("Anas")
	assert.Equal(t, "Hello Anas", result, "Result must be 'Hello Anas'")
	fmt.Println("TestHelloWorld with assert done")
}

func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("Anas")
	require.Equal(t, "Hello Anas", result, "Result must be 'Hello Anas'")
	fmt.Println("TestHelloWorld with assert done")
}

//func TestHelloWorld(t *testing.T) {
//	result := HelloWorld("Anas")
//	if result != "Hello Anas" {
//		// error
//		panic("result is not 'Hello Anas'")
//	}
//	fmt.Println("Hello World One Done")
//}

func TestHelloWorldOne(t *testing.T) {
	result := HelloWorld("Anas")
	if result != "Hello Anas" {
		// error
		//panic("result is not 'Hello Anas'")
		t.Fail()
	}
	fmt.Println("Hello World One Done")
}

func TestHelloWorldTwo(t *testing.T) {
	result := HelloWorld("Anas")
	if result != "Hello Anas" {
		// error
		//panic("result is not 'Hello Anas'")
		t.FailNow()
	}
	fmt.Println("Hello World Two Done")
}

func TestHelloWorldThree(t *testing.T) {
	result := HelloWorld("Anas")
	if result != "Hello Anas" {
		// error
		//panic("result is not 'Hello Anas'")
		t.Error("Result is not 'Hello Anas'")
	}
	fmt.Println("Hello World Three Done")
}

func TestHelloWorldFour(t *testing.T) {
	result := HelloWorld("Anas")
	if result != "Hello Anas" {
		// error
		//panic("result is not 'Hello Anas'")
		t.Fatal("Result is not 'Hello Anas'")
	}
	fmt.Println("Hello World Four Done")
}
