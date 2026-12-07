// rea decompile_all
// name: main.newTunBatchReader.func1
// address: 0x6e5400
// body: available
// range: 0x6e5400-0x6e54e4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_newTunBatchReader_func1(uintptr fd)

{
  dword extraout_EAX;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *puVar1;
  undefined8 extraout_RAX_01;
  undefined8 extraout_RAX_02;
  undefined8 uVar2;
  uint64 val;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  int unaff_RDX;
  void *x;
  uintptr in_RSI;
  undefined8 *extraout_RSI;
  undefined8 *puVar3;
  uintptr extraout_RSI_00;
  void *~r0;
  uintptr in_R8;
  uintptr extraout_R8;
  syscall_Errno in_R9;
  syscall_Errno extraout_R9;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  
                    /* Unresolved local var: error * &optionErr@[???]
                       Unresolved local var: uintptr flags@[???]
                       Unresolved local var: syscall.Errno errno@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
    in_RSI = extraout_RSI_00;
    in_R8 = extraout_R8;
    in_R9 = extraout_R9;
  }
  puVar3 = *(undefined8 **)(unaff_RDX + 8);
  syscall_Syscall(0x48,fd,3,0,in_RSI,in_R8,in_R9);
  if (val != 0) {
    runtime_convT64(val,x);
    *puVar3 = &PTR_DAT_00ad1058;
    uVar2 = extraout_RAX_01;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11_00 = extraout_RAX_02;
      extraout_R11_00[1] = extraout_RCX_00;
      uVar2 = extraout_RAX_02;
    }
    puVar3[1] = uVar2;
    return;
  }
  if ((extraout_EAX >> 0xb & 1) == 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0);
    extraout_RAX[1] = 0x2e;
    *extraout_RAX = &DAT_0076ebe2;
    *puVar3 = &PTR_DAT_00ad1138;
    puVar1 = extraout_RAX;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_RAX_00;
      extraout_R11[1] = extraout_RCX;
      puVar1 = extraout_RAX_00;
      puVar3 = extraout_RSI;
    }
    puVar3[1] = puVar1;
  }
  return;
}

