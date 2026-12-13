; Prime check: 1 if n is prime, else 0. Prints 1 or 0 for 17 and 18.
(defun prime (n)
  (if (< n 2)
      0
      (let ((d 2) (ok 1))
        (while (and ok (<= (* d d) n))
          (if (= (mod n d) 0) (setq ok 0))
          (setq d (+ d 1)))
        ok)))
(print-int (prime 17))
(print-char #\newline)
(print-int (prime 18))
(print-char #\newline)
