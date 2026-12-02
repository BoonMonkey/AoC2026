package day02

type Day struct{}

func (d Day) Part1(input string) (string, error) {
	splitInput := strings.Split(input, "")
  splitInstruction := strings.Split(instruction, "")
  startPos := 0
  distanceTravelled := 0

  for _, char := range splitInstruction {
    for i := startPos; i < len(splitInput); i++ {
      if char == splitInput[i] && i != startPos {
        startPos = i
        distanceTravelled = i
        break
      }
    }
  }
	return strconv.Itoa(distanceTravelled), nil
}

func (d Day) Part2(input string) (string, error) {
	return "todo", nil
}
