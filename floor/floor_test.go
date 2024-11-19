package floor

import (
	"fmt"
	"reflect"
	"testing"
)

func TestReadFloorFileWellFormated(t *testing.T) {
	testedFloorFiles := []string{"../floor-files/exemple", "../floor-files/beaupasbeau", "../floor-files/validation"}
	expectedFloorContents := [][][]int{
		{
			{1, 1, 3, 4},
			{1, 1, 4, 3},
			{0, 0, 2, 2},
			{0, 0, 2, 2},
		},
		{
			{0, 0, 1, 0, 2, 2, 2, 2},
			{0, 0, 1, 0, 2, 2, 2, 2},
			{0, 0, 1, 0, 2, 2, 2, 2},
			{0, 0, 1, 1, 0, 0, 0, 0},
			{0, 0, 0, 1, 1, 1, 0, 0},
			{2, 2, 0, 0, 0, 1, 0, 0},
			{2, 2, 2, 0, 0, 1, 0, 0},
			{2, 2, 2, 0, 0, 1, 0, 0},
		},
		{
			{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0},
			{1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 1, 2, 1, 2, 2, 2, 1},
			{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
			{1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1},
			{0, 2, 0, 2, 0, 2, 2, 1, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
			{1, 2, 2, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 0, 2, 0, 1, 2, 2, 2, 1},
			{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0},
		},
	}

	for i := 0; i < len(testedFloorFiles); i++ {
		if !reflect.DeepEqual(readFloorFromFile(testedFloorFiles[i]), expectedFloorContents[i]) {
			t.Error("FloorFile", i, testedFloorFiles[i], " failed")
		} else {
			fmt.Println("FloorFile ", i, testedFloorFiles[i], " succeed")
		}
	}

	t.Failed()
}

func TestUpdateFromFileFloor(t *testing.T) {
	floor := Floor{
		fullContent: readFloorFromFile("../floor-files/updateFromFileFloorFullContent"),
	}

	floor.updateFromFileFloor(7, 0)

	if reflect.DeepEqual(floor.content, readFloorFromFile("../floor-files/updateFromFileFloorContent")) {
		t.Error("Doesn't work")
	}

}

/*
  	{{0, 2, 0, 2, 0}
	{0, 2, 0, 2, 0}
	{1, 2, 2, 2, 1}
	{0, 1, 0, 1, 0}}*/
