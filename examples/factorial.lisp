; Teacher's task: factorial of 4, recursive implementation.
; The function is translated to a CISC subroutine (call/ret + stack frame),
; main prints the result: 24.
(defun factorial (n)
  (if (<= n 1)
      1
      (* n (factorial (- n 1)))))

(print-int (factorial 4))
(print-char #\newline)
