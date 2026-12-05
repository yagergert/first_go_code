package main

import (
	"fmt"
	"strconv"
	"math"
)

func main() {
	dop_ex()
	// test()
}

// 1 ex - Выводит квадраты натуральных чисел от 1 до 10. Квадрат каждого числа должен выводиться в новой строке. - ready
func first_ex() {
	println("\nПервое задание\n\n")
	print("Возведение в квадрат: ")
	var a int = 0
	for a < 10 {
		a += 1
		fmt.Printf("\n%v квадрат числа %v ", a*a, a)
	}

}

// 2 ex - Дано неотрицательное целое число. Найдите число десятков (то есть вторую цифру справа
// На вход дается натуральное число, не превосходящее 10000
// Выведите одно целое число - число десятков. - ready
func second_ex() {
	println("\nВторое задание\n\n")

	var a int = 1242
	b := strconv.Itoa(a)
	fmt.Printf("Десяток числа %v: %v", b, b[len(b)-2:len(b)-1])
}

// 3 ex - По данному (любому) трехзначному числу определите, все ли его цифры различны
// На вход подается одно натуральное трехзначное число
// Выведите "YES", если все цифры числа различны, в противном случае - "NO". - ready
func third_ex() {
	println("\nТретье задание\n\n")
	num := 012
	str_num := strconv.Itoa(num)
	breaker := 0
	for i := 0; i < len(str_num); i++ {
		if breaker == 1 {
			break
		}
		for i2 := 0; i2 < len(str_num); i2++ {
			// fmt.Printf("i == %v, i2 == %v\n", i, i2)
			if i == i2 {
				continue
			} else if string(str_num[i]) == string(str_num[i2]) {
				println("NO")
				breaker = 1
				break
			} else if string(str_num[i]) != string(str_num[i2]) {
				continue
			}
		}
	}
	if breaker == 0 {
		println("YES")
	}
}

// 4 ex
// - Напишите программу, которая
// в последовательности чисел находит сумму двузначных чисел, кратных 8.
// Программа в первой строке получает на вход число n - количество чисел в последовательности,
// во второй строке -- n чисел, входящих в данную последовательность.
func fourth_ex() {
	println("\nЧетвертое задание\n\n")

	count := 0
	temp_num := 0
	itog_num := 0
	print("Выберите кол-во чисел для ввода: ")
	fmt.Scan(&count)
	println("")
	for i := 1; i <= count; i++ {
		fmt.Printf("Введите %v-ое число для проверки: ", i)
		fmt.Scan(&temp_num)
		if len(strconv.Itoa(temp_num)) == 2 && temp_num%8 == 0 {
			itog_num += temp_num
		}
	}
	fmt.Printf("\nСумма двузначных чисел, кратных 8 = %v", itog_num)
}

// 5 ex - Вклад в банке составляет x рублей. Ежегодно он увеличивается на p процентов, после чего дробная часть копеек отбрасывается. Каждый год сумма вклада становится больше. Определите, через сколько лет вклад составит не менее y
// Программа получает на вход три натуральных числа: x, p, y
// Программа должна вывести одно целое число. - ready
func fifth_ex() {
	println("\nПятое задание\n\n")

	vklad := 12312
	year_percentage := 10
	needable_summ := 2321111
	year_amount := 0
	for vklad < needable_summ {
		vklad += vklad / year_percentage
		year_amount += 1
		fmt.Printf("\nВклад: %v Количество лет: %v", vklad, year_amount)
	}
	print(year_amount)
}

// 6 ex - Даны два числа. Определить цифры, входящие в запись как первого, так и второго числа
// Программа получает на вход два числа. Гарантируется, что цифры в числах не повторяются. Числа в пределах от 0 до 10000
// Программа должна вывести цифры, которые имеются в обоих числах, через пробел. Цифры выводятся в порядке их нахождения в первом числе. - ready
func sixth_ex() {
	print("\nШестое задание\n\n")
	num1 := 451
	num2 := 1234
	str_num1 := strconv.Itoa(num1)
	str_num2 := strconv.Itoa(num2)
	fmt.Printf("Первое число: %v\nВторое число: %v\n", num1, num2)
	print("Цифры входящие в запись обоих чисел: ")
	for i := 0; i < len(str_num1); i++ {
		for i2 := 0; i2 < len(str_num2); i2++ {
			if str_num1[i] == str_num2[i2] {
				fmt.Printf("%v ", string(str_num1[i]))
			}
		}
	}
}

// 7 ex - На ввод подается целое число. Если число положительное - вывести сообщение "Число положительное", если число отрицательное - "Число отрицательное". Если подается ноль - вывести сообщение "Ноль". Выводить сообщение без кавычек. - ready
func seventh_ex() {
	print("\nСедьмое задание\n\n")

	a := 0
	if a < 0 {
		fmt.Printf("Число %v отрицательное", a)
	} else if a > 0 {
		fmt.Printf("Число %v положительное", a)
	} else {
		fmt.Printf("Число %v - ноль", a)
	}
}

// 8 ex

// Формат входных данных
// На вход подается одно натуральное трехзначное число.

// Формат выходных данных
// Выведите "YES", если все цифры числа различны, в противном случае - "NO".
// Дано неотрицательное целое число. Найдите и выведите первую цифру числа.

// Дубликат третьего - ready

func eighth_ex() {
	print("\nВосьмое задание\n\n")

	third_ex()
}

// 9 ex - Дано неотрицательное целое число. Найдите и выведите первую цифру числа.

// Формат входных данных
// На вход дается натуральное число, не превосходящее 10000.

// Формат выходных данных
// Выведите одно целое число - первую цифру заданного числа. - ready
func nineth_ex() {
	print("\nДевятое задание\n\n")

	a := 3224
	str_a := strconv.Itoa(a)
	fmt.Printf("%v", str_a[0:1])
}

// 10
// Определите является ли билет счастливым. Счастливым считается билет, в шестизначном номере которого сумма первых трёх цифр совпадает с суммой трёх последних.

// Формат входных данных
// На вход подается номер билета - одно шестизначное число.

// Формат выходных данных
// Выведите "YES", если билет счастливый, в противном случае - "NO". - ready
func tenth_ex() {
	print("\nДесятое задание\n\n")

	ticket := 123330
	str_number := strconv.Itoa(ticket)
	first_half := 0
	second_half := 0

	fmt.Printf("Число билета: %v\n", ticket)
	// первой половине подать переведенные из стринга в интегер цифры первой половины билета и также для второй но цифры второй половины билета
	for i := 0; i < len(str_number); i++ {
		if i < len(str_number)/2 {
			first_half += int(str_number[i] - '0')
		} else {
			second_half += int(str_number[i] - '0')
		}
	}

	if first_half == second_half {
		println("YES, счастливый билет\n")
	} else {
		println("NO, несчастливый билет\n")
	}
}

// 11

// Требуется определить, является ли данный год високосным, напомним:
// Год является високосным если он соответствует хотя бы одному из нижеперечисленных условий:
// - кратен 400;
// - кратен 4, но не кратен 100.

// Входные данные
// Вводится единственное число - номер года (целое, положительное, не превышает 10000).

// Выходные данные
// Требуется вывести слово YES, если год является високосным и NO - в противном случае.

func eleventh_ex() {
		print("\nОдиннадцатое задание\n\n")

	year := 2024

	if (year%400 == 0) || (year%4 == 0 && year%100 != 0) {
		print("YES")
	} else {
		print("NO")
	}
}

// 12
// Внутри функции main необходимо написать программу:

// На первом этапе на стандартный ввод подается 10 целых положительных чисел, которые должны быть записаны в порядке ввода в массив из 10 элементов.
//

// Тип чисел, входящих в массив, должен соответствовать минимально возможному целому беззнаковому типу.

// Имя массива который вы должны сами создать workArray (условие обязательное). Для чтения из стандартного ввода уже импортирован пакет fmt.

// На втором этапе на стандартный ввод подаются еще 3 пары чисел - индексы элементов этого массива, которые требуется поменять местами
// (если такая пара чисел 3 и 7, значит в массиве элемент с 3 индексом нужно поменять местами с элементом, индекс которого 7).

// Элементы полученного массива должны быть выведены через пробел на стандартный вывод. Далее автоматически будет проведена проверка используемых типов, результат которой будет добавлен к вашему ответу.

// Использование массива - обязательное условие!

// Sample Input:

// 99 151 137 71 117 187 20 93 187 67 1 2 3 5 7 8
// Sample Output:

// 99 137 151 187 117 71 20 187 93 67 type ok

func twelth_ex() {
	print("\nДвенадцатое задание\n\n\n\n")
	// Получение данных
	workArray := [10]uint8{}
	first_couple := [2]uint8{}
	second_couple := [2]uint8{}
	third_couple := [2]uint8{}

	for i := 0; i < len(workArray); i++ {
		fmt.Printf("Введите %v число массива: ", i+1)
		fmt.Scan(&workArray[i])
	}
	workArray_copy := workArray

	for i := 0; i < len(first_couple); i++ {
		fmt.Printf("Введите %v индекс первой пары индексов: ", i+1)
		fmt.Scan(&first_couple[i])
	}
	for i := 0; i < len(second_couple); i++ {
		fmt.Printf("Введите %v индекс второй пары индексов: ", i+1)
		fmt.Scan(&second_couple[i])
	}
	for i := 0; i < len(third_couple); i++ {
		fmt.Printf("Введите %v индекс третьей пары индексов: ", i+1)
		fmt.Scan(&third_couple[i])
	}

	// Вывод данных
	print("\n\n\n\nМассив чисел:\n")
	for i := 0; i < len(workArray); i++ {
		fmt.Printf("%v ", workArray[i])
	}
	print("\n\nПервая пара индексов:\n")
	for i := 0; i < len(first_couple); i++ {
		fmt.Printf("%v ", first_couple[i])
	}
	print("\n\nВторая пара индексов:\n")
	for i := 0; i < len(second_couple); i++ {
		fmt.Printf("%v ", second_couple[i])
	}
	print("\n\nТретья пара индексов:\n")
	for i := 0; i < len(third_couple); i++ {
		fmt.Printf("%v ", third_couple[i])
	}

	// Перемещение чисел
	workArray[first_couple[0]] = workArray_copy[first_couple[1]]
	workArray[first_couple[1]] = workArray_copy[first_couple[0]]

	workArray[second_couple[0]] = workArray_copy[second_couple[1]]
	workArray[second_couple[1]] = workArray_copy[second_couple[0]]

	workArray[third_couple[0]] = workArray_copy[third_couple[1]]
	workArray[third_couple[1]] = workArray_copy[third_couple[0]]

	print("\n\n\nМассив чисел с перемещенными парами индексов:\n")
	for i := 0; i < len(workArray); i++ {
		fmt.Printf("%v ", workArray[i])
	}
	print("\n\n\n\n\n")

}

// func test() {
// 	workArray := [10]uint8{}
// 	first_couple := [2]uint8{}
// 	second_couple := [2]uint8{}
// 	third_couple := [2]uint8{}
// 	for i := 0; i < len(workArray); i++ {
// 		fmt.Printf("Введите %v число массива: ", i+1)
// 		fmt.Scan(&workArray[i])
// 	}
// 	for i := 0; i < len(first_couple); i++ {
// 		fmt.Printf("Введите %v число первой пары: ", i+1)
// 		fmt.Scan(&first_couple[i])
// 	}
// 	for i := 0; i < len(second_couple); i++ {
// 		fmt.Printf("Введите %v число второй пары: ", i+1)
// 		fmt.Scan(&second_couple[i])
// 	}
// 	for i := 0; i < len(third_couple); i++ {
// 		fmt.Printf("Введите %v число третьей пары: ", i+1)
// 		fmt.Scan(&third_couple[i])
// 	}
// 	println("")

// 	for i := 0; i < len(workArray); i++ {
// 		fmt.Printf("%v ", workArray[i])
// 	}
// 	println("")
// 	for i := 0; i < len(first_couple); i++ {
// 		fmt.Printf("%v ", first_couple[i])
// 	}
// 	println("")

// 	for i := 0; i < len(second_couple); i++ {
// 		fmt.Printf("%v ", second_couple[i])
// 	}
// 	println("")

// 	for i := 0; i < len(third_couple); i++ {
// 		fmt.Printf("%v ", third_couple[i])
// 	}
// }

// Вычислить период колебаний математического маятника найти циклическую частоту

func dop_ex(){
	fmt.Printf("Период колебаний t = %.2f секунд", T())
}

func T() float64{
	w := W()
	t := 6.0/w
	return t
}

func W() float64{
	
	k := 150.0
	print("Введите жесткость пружины k (в Н/м): ")
	fmt.Scan(&k)
	m := M()
	w := math.Sqrt(k/m)
	return w
}

func M() float64{
	p := 7800.0
	v := 23.7
	print("Введите плотность материала p (в кг/куб. метр): ")
	fmt.Scan(&p)
	print("Введите объем v (в кубических метрах): ")
	fmt.Scan(&v)
	m := p*v
	return m
}

// func R() int{
// 	r := 100
// 	return r
// }



// Найти t
// период колебаний t = 6/w
// циклическая частота колебаний пружинного маятника w = sqrt(k/m)
// k = 150
// масса m = p*v