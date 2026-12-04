let nums = [1; 2; 3; 4; 5; 6]

let double = List.map (fun x -> x * 2) nums
let even = List.filter (fun x -> x % 2 = 0) nums
printfn "Double: %A" double
printfn "Even: %A" even

let sum = List.fold (fun total x -> total + x) 0 nums
printfn "Sum: %d" sum

let multiply x y = x * y
let triple = multiply 3
let tripled = List.map triple [1; 2; 3]
printfn "Triple [1; 2; 3]: %A" tripled

let oddSquares =
    nums
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)
printfn "Odd squares: %A" oddSquares
