(ns java-interop
  (:import [java.util ArrayList HashMap]))

(println "Absolute Value (Math/abs -25):" (Math/abs -25))
(println "Current Time (System/currentTimeMillis):" (System/currentTimeMillis))

(def jlist (ArrayList.))
(.add jlist "Apple")
(.add jlist "Mango")

(def jmap (HashMap.))
(.put jmap "Name" "Naman")
(.put jmap "Age" 20)

(println "Java ArrayList:" jlist)
(println "Java HashMap:" jmap)

(def clj-vec [1 2 3 4])
(def java-list (ArrayList. clj-vec))
(println "Clojure to Java ArrayList:" java-list)

(def converted-vec (vec java-list))
(println "Java ArrayList to Clojure vector:" converted-vec)
