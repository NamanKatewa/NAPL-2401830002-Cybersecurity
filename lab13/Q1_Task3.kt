import kotlin.math.abs

fun main() {
    print("Enter an integer: ")
    val input = readLine()?.trim() ?: ""
    val number = input.toLongOrNull()
    if (number == null) {
        println("Invalid integer input.")
        return
    }

    val digits = abs(number).toString().map { Character.getNumericValue(it) }
    val average = digits.average()

    println("Number           : $number")
    println("Digits           : ${digits.joinToString(", ")}")
    println("Digit count      : ${digits.size}")
    println("Average of digits: ${"%.2f".format(average)}")
}
