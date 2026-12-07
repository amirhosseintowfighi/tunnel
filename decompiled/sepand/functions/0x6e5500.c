// rea decompile_all
// name: main.discardTun.func1
// address: 0x6e5500
// body: available
// range: 0x6e5500-0x6e579b inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_discardTun_func1(uintptr fd)

{
  int n;
  int *r1;
  error err;
  char extraout_AL;
  char extraout_AL_00;
  char extraout_AL_01;
  dword extraout_EAX;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *puVar1;
  undefined8 extraout_RAX_01;
  undefined8 extraout_RAX_02;
  undefined8 uVar2;
  void *pvVar3;
  int extraout_RAX_03;
  undefined8 extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  undefined8 *puVar4;
  uint64 val;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  void *y;
  void *extraout_RCX_01;
  void *pvVar5;
  void *extraout_RCX_02;
  int unaff_RDX;
  void *x;
  undefined **extraout_RBX;
  char cVar6;
  undefined8 *extraout_RSI;
  bool ~r0;
  undefined1 extraout_DIL;
  undefined1 extraout_DIL_00;
  undefined1 ~r0_00;
  void *~r0_01;
  uintptr in_R8;
  uintptr extraout_R8;
  syscall_Errno in_R9;
  syscall_Errno extraout_R9;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  uintptr uStack0000000000000008;
  __uint8 in_stack_ffffffffffffff90;
  internal_abi_ITab *in_stack_ffffffffffffffa8;
  uintptr err_itab;
  int buffer_len;
  int buffer_cap;
  uint8 *err_data;
  uint8 *buffer_ptr;
  
  uStack0000000000000008 = fd;
                    /* Unresolved local var: int * &dropped@[???]
                       Unresolved local var: error * &readErr@[???]
                       Unresolved local var: uintptr flags@[???]
                       Unresolved local var: syscall.Errno errno@[???]
                       Unresolved local var: []uint8 buffer@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
    in_R8 = extraout_R8;
    in_R9 = extraout_R9;
  }
  n = *(int *)(unaff_RDX + 0x10);
  r1 = *(int **)(unaff_RDX + 0x28);
  puVar4 = *(undefined8 **)(unaff_RDX + 8);
  syscall_Syscall(0x48,uStack0000000000000008,3,0,(uintptr)r1,in_R8,in_R9);
  if (val != 0) {
    runtime_convT64(val,x);
    *puVar4 = &PTR_DAT_00ad1058;
    uVar2 = extraout_RAX_01;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11_00 = extraout_RAX_02;
      extraout_R11_00[1] = extraout_RCX_00;
      uVar2 = extraout_RAX_02;
    }
    puVar4[1] = uVar2;
    return;
  }
  if ((extraout_EAX >> 0xb & 1) == 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
    extraout_RAX[1] = 0x22;
    *extraout_RAX =
         "TUN descriptor must be nonblockingpacket lane worker already runningcertificate paths must be absolute: day-of-year does not match monthflag provided but not defined: -%shttp: connection has been hijackedhttp: invalid Content-Length of %qBaseContext returned a nil contexttoo many references: cannot spliceslice bounds out of range [:%x:%y]slice bounds out of range [%x:%y:]SIGURG: urgent condition on socketruntime: standard file descriptor out of memory allocating allArenas... too many potential issues ...\n/gc/finalizers/executed:finalizers/memory/classes/heap/objects:bytesruntime.SetFinalizer: cannot pass attempt to drain too many elementsspmc capacity must be a power of 2too many pages allocated in chunk?mspan.ensureSwept: m is not lockedruntime: netpollBreak write failedforEachP: sched.safePointWait != 0schedule: spinning with local workentersyscallblock inconsistent bp entersyscallblock inconsistent sp runtime: g is running but p is notinvalid timer channel: no capacityexpected an RSA public key, got %Tconnection doesn\'t support Ed25519tls: malformed key_share extensionTLS 1.3, server CertificateVerify"
    ;
    *puVar4 = &PTR_DAT_00ad1138;
    puVar1 = extraout_RAX;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_RAX_00;
      extraout_R11[1] = extraout_RCX;
      puVar1 = extraout_RAX_00;
      puVar4 = extraout_RSI;
    }
    puVar4[1] = puVar1;
    return;
  }
  pvVar3 = (void *)0x0;
  do {
    if (0x3ff < (int)pvVar3) {
      return;
    }
    err.data = pvVar3;
    err.tab = in_stack_ffffffffffffffa8;
                    /* Unresolved local var: int n@[???]
                       Unresolved local var: error e@[???] */
    syscall_read(uStack0000000000000008,in_stack_ffffffffffffff90,n,err);
    if (extraout_RBX == &PTR_DAT_00ad1058) {
      runtime_ifaceeq((internal_abi_ITab *)&PTR_DAT_00ad1058,&DAT_0077e608,y,~r0);
      ~r0_00 = extraout_DIL;
      cVar6 = extraout_AL;
    }
    else {
      cVar6 = '\0';
      ~r0_00 = ~r0;
    }
    if (cVar6 != '\0') {
      return;
    }
    if (extraout_RBX == &PTR_DAT_00ad1058) {
      runtime_ifaceeq((internal_abi_ITab *)&PTR_DAT_00ad1058,&DAT_0077e608,y,(bool)~r0_00);
      cVar6 = extraout_AL_00;
      ~r0_00 = extraout_DIL_00;
    }
    else {
      cVar6 = '\0';
    }
    if (cVar6 != '\0') {
      return;
    }
    if ((extraout_RBX != &PTR_DAT_00ad1058) ||
       (runtime_ifaceeq((internal_abi_ITab *)&PTR_DAT_00ad1058,&DAT_0077d8e0,y,(bool)~r0_00),
       extraout_AL_01 == '\0')) {
      pvVar5 = io_EOF.data;
      if (extraout_RBX != (undefined **)0x0) {
        *puVar4 = extraout_RBX;
        pvVar3 = y;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar2 = puVar4[1];
          runtime_gcWriteBarrier2();
          *extraout_R11_02 = extraout_RCX_02;
          extraout_R11_02[1] = uVar2;
          puVar4 = extraout_RAX_05;
          pvVar3 = extraout_RCX_02;
        }
        puVar4[1] = pvVar3;
        return;
      }
      if (extraout_RAX_03 == 0) {
        *puVar4 = io_EOF.tab;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_01 = extraout_RCX_01;
          extraout_R11_01[1] = extraout_RAX_04;
          pvVar5 = extraout_RCX_01;
        }
        puVar4[1] = pvVar5;
        return;
      }
      *r1 = *r1 + 1;
    }
                    /* Unresolved local var: int work@[???] */
    pvVar3 = (void *)((int)pvVar3 + 1);
  } while( true );
}

