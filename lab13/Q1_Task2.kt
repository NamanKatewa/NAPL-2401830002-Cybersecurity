fun main() {
    print("Enter department code (IT / HR / FIN / SALES): ")
    val deptCode = readLine()?.trim()?.uppercase() ?: ""

    print("Enter years of experience: ")
    val years = readLine()?.trim()?.toIntOrNull()
    if (years == null) {
        println("Invalid years input.")
        return
    }

    print("Enter base salary: ")
    val salary = readLine()?.trim()?.toDoubleOrNull()
    if (salary == null) {
        println("Invalid salary input.")
        return
    }

    val bonusRate = when (deptCode) {
        "IT"    -> if (years > 5) 0.20 else 0.10
        "HR"    -> if (years > 3) 0.15 else 0.08
        "FIN"   -> if (years > 4) 0.18 else 0.09
        "SALES" -> if (years > 2) 0.12 else 0.05
        else    -> 0.10
    }

    val bonus = salary * bonusRate
    println("-------------------------------------")
    println("Department         : $deptCode")
    println("Years of experience: $years")
    println("Bonus rate         : ${(bonusRate * 100).toInt()}%")
    println("Base salary        : ${"%.2f".format(salary)}")
    println("Bonus amount       : ${"%.2f".format(bonus)}")
}
