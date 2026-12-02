(ns exception-handling)

(defn trigger-custom-error []
  (throw (ex-info "Custom validation error" {:type :validation :code 400})))

(try
  (/ 10 0)
  (catch ArithmeticException e
    (println "Caught ArithmeticException:" (.getMessage e)))
  (finally
    (println "First block completed")))

(try
  (.length nil)
  (catch NullPointerException e
    (println "Caught NullPointerException"))
  (finally
    (println "Second block completed")))

(try
  (trigger-custom-error)
  (catch clojure.lang.ExceptionInfo e
    (println "Caught Custom Error:" (ex-message e))
    (println "Error Data:" (ex-data e))
    (println "Program recovered"))
  (finally
    (println "Third block completed")))
