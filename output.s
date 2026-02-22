.intel_syntax noprefix
.data
    str_0: .ascii "hola mundo!\n"
    str_1: .ascii "este es nuestro compilador, che\n"
    str_2: .ascii "y ahora otro numero:\n"

.bss
    golazos: .quad 0
    messi: .quad 0

.text
.global _start
_start:
    # mostra string
    mov rax, 1
    mov rdi, 1
    lea rsi, [rip + str_0]
    mov rdx, 12
    syscall
    # mostra string
    mov rax, 1
    mov rdi, 1
    lea rsi, [rip + str_1]
    mov rdx, 32
    syscall
    mov rax, 10
    mov [rip + golazos], rax
    mov rax, [rip + golazos]
    # mostra expression (int)
    call print_int
    # mostra string
    mov rax, 1
    mov rdi, 1
    lea rsi, [rip + str_2]
    mov rdx, 21
    syscall
    mov rax, 30
    mov [rip + messi], rax
    mov rax, [rip + messi]
    # mostra expression (int)
    call print_int
    # exit
    mov rax, 60
    mov rdi, 0
    syscall

# print_int routine
print_int:
    push rbp
    mov rbp, rsp
    sub rsp, 32
    mov rcx, 10
    lea rsi, [rbp - 1]
    mov byte ptr [rsi], 10 # newline
    mov rdx, 1
pi_loop:
    xor rdx, rdx
    div rcx
    add dl, '0'
    dec rsi
    mov [rsi], dl
    inc rdx
    test rax, rax
    jnz pi_loop
    
    # sys_write
    mov rax, 1
    mov rdi, 1
    # rsi points to the start of the string, rdx has the length
    syscall
    leave
    ret
