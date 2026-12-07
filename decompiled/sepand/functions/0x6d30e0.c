// rea decompile_all
// name: main.newTunBatchReader
// address: 0x6d30e0
// body: available
// range: 0x6d30e0-0x6d32ab inclusive
// range: 0x6d32ad-0x6d32ca inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d32a7 to 0x41ca00 runtime.panicdottypeI (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x006d3296) */

void main_newTunBatchReader(os_File *file,int mtu,func________uint8__error_ **~r0,error ~r1)

{
  os_rawConn *extraout_RAX;
  os_rawConn *extraout_RAX_00;
  os_rawConn *c;
  int extraout_RAX_01;
  int extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 *puVar1;
  undefined8 *extraout_RAX_05;
  void *in_RDI;
  void *~r0_00;
  void *extraout_RDI;
  undefined8 *extraout_R11;
  int *extraout_R11_00;
  int unaff_R14;
  int in_XMM15_Qa;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffffa8;
  int local_30 [2];
  int local_20;
  func_uintptr_ *local_18;
  int *local_10;
  
                    /* Unresolved local var: main.tunBatchBuffer * buffer@[???]
                       Unresolved local var: error optionErr@[???]
                       Unresolved local var: syscall.RawConn raw@[???]
                       Unresolved local var: error err@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI;
  }
  if ((file == (os_File *)0x0) || (0x20e8 < mtu - 0x240U)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_05[1] = 0x24;
    *extraout_RAX_05 = &DAT_00769d3c;
    return;
  }
                    /* Unresolved local var: error err@[???] */
  runtime_mallocgcSmallScanNoHeaderSC1(8,(internal_abi_Type *)&DAT_00a95dd0,true,in_RDI);
  c = extraout_RAX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = file;
    c = extraout_RAX_00;
  }
  c->file = file;
  local_18 = main_newTunBatchReader_func1;
  local_10 = local_30;
  local_30[0] = in_XMM15_Qa;
  os___rawConn__Control(c,&local_18,in_stack_ffffffffffffffa8);
  if (extraout_RAX_01 != 0) {
    return;
  }
  if (local_30[0] != 0) {
    return;
  }
  runtime_newobject((internal_abi_Type *)&DAT_00abee98,(void *)0x0);
  *(int *)(extraout_RAX_02 + 0x10300) = mtu + 1;
  local_20 = extraout_RAX_02;
  runtime_mallocgcSmallScanNoHeaderSC4(0x20,(internal_abi_Type *)&DAT_00aa7e90,true,~r0_00);
  *extraout_RAX_03 = main_newTunBatchReader_func2;
  if (runtime_writeBarrier._0_4_ == 0) {
    puVar1 = extraout_RAX_03;
  }
  else {
    runtime_gcWriteBarrier2();
    *extraout_R11_00 = local_20;
    extraout_R11_00[1] = (int)c;
    puVar1 = extraout_RAX_04;
  }
  puVar1[1] = local_20;
  puVar1[2] = &PTR_DAT_00ad3620;
  puVar1[3] = c;
  return;
}

