package exercises

import "fmt"

func ExampleTotalSteps() {
	fmt.Println(TotalSteps([]int{8500, 12000, 4300}))
	fmt.Println(TotalSteps([]int{}))

	// Output:
	// 24800
	// 0
}

func ExampleAverageSteps() {
	fmt.Println(AverageSteps([]int{8500, 12000, 4300}))
	fmt.Println(AverageSteps([]int{5000, 6001}))
	fmt.Println(AverageSteps([]int{}))

	// Output:
	// 8266
	// 5500
	// 0
}

func ExampleGoalDays() {
	steps := []int{8500, 12000, 4300, 10000, 9999}
	fmt.Println(GoalDays(steps, 10000))
	fmt.Println(GoalDays(steps, 5000))
	fmt.Println(GoalDays([]int{}, 5000))

	// Output:
	// 2
	// 4
	// 0
}

func ExampleAlwaysReached() {
	fmt.Println(AlwaysReached([]int{8500, 12000, 10000}, 8000))
	fmt.Println(AlwaysReached([]int{8500, 12000, 10000}, 8500))
	fmt.Println(AlwaysReached([]int{8500, 12000, 10000}, 9000))
	fmt.Println(AlwaysReached([]int{4300, 12000}, 8000))
	fmt.Println(AlwaysReached([]int{}, 8000))

	// Output:
	// true
	// true
	// false
	// false
	// true
}

func ExampleBestDay() {
	fmt.Println(BestDay([]int{8500, 12000, 4300}))
	fmt.Println(BestDay([]int{9000, 4000, 9000}))
	fmt.Println(BestDay([]int{4300, 8500, 12000}))
	fmt.Println(BestDay([]int{7000}))

	// Output:
	// 2
	// 1
	// 3
	// 1
}

func ExampleMissingSteps() {
	steps := []int{8500, 12000, 4300, 10000}
	fmt.Println(MissingSteps(steps, 10000))
	fmt.Println(steps)
	fmt.Println(MissingSteps([]int{}, 10000))

	// Output:
	// [1500 0 5700 0]
	// [8500 12000 4300 10000]
	// []
}

func ExampleGoalDayNumbers() {
	steps := []int{8500, 12000, 4300, 10000}
	fmt.Println(GoalDayNumbers(steps, 10000))
	fmt.Println(GoalDayNumbers(steps, 4000))
	fmt.Println(GoalDayNumbers(steps, 20000))

	// Output:
	// [2 4]
	// [1 2 3 4]
	// []
}

func ExampleLongestStreak() {
	fmt.Println(LongestStreak([]int{9000, 4000, 8000, 11000, 10000, 3000}, 8000))
	fmt.Println(LongestStreak([]int{9000, 9000, 4000, 9000}, 8000))
	fmt.Println(LongestStreak([]int{9000, 9000, 9000}, 8000))
	fmt.Println(LongestStreak([]int{4000, 3000}, 8000))
	fmt.Println(LongestStreak([]int{}, 8000))

	// Output:
	// 3
	// 2
	// 3
	// 0
	// 0
}
