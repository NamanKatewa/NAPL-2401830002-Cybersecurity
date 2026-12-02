#r "nuget: Microsoft.Data.Sqlite"
open Microsoft.Data.Sqlite

let connection = new SqliteConnection("Data Source=students.db")
connection.Open()

let execute sql =
    use cmd = new SqliteCommand(sql, connection)
    cmd.ExecuteNonQuery() |> ignore

let readStudents () =
    use cmd = new SqliteCommand("SELECT Id, Name, Age FROM Students ORDER BY Id", connection)
    use reader = cmd.ExecuteReader()
    let mutable found = false
    while reader.Read() do
        found <- true
        printfn "  ID: %d | Name: %s | Age: %d"
            (reader.GetInt32(0))
            (reader.GetString(1))
            (reader.GetInt32(2))
    if not found then
        printfn "  (no records)"

execute """
CREATE TABLE IF NOT EXISTS Students (
    Id INTEGER PRIMARY KEY,
    Name TEXT NOT NULL,
    Age INTEGER NOT NULL
)
"""

execute "DELETE FROM Students"

execute """
INSERT INTO Students (Id, Name, Age)
VALUES (1, 'Naman', 20), (2, 'Alice', 21)
"""
printfn "After CREATE:"
readStudents()

printfn "\nAfter READ:"
readStudents()

execute """
UPDATE Students
SET Name = 'Naman Katewa', Age = 21
WHERE Id = 1
"""
printfn "\nAfter UPDATE:"
readStudents()

execute "DELETE FROM Students WHERE Id = 2"
printfn "\nAfter DELETE:"
readStudents()

connection.Close()
