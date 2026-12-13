; Greatest common divisor, recursive.
(defun gcd (a b)
  (if (= b 0) a (gcd b (mod a b))))
(print-int (gcd 48 18))
(print-char #\newline)
