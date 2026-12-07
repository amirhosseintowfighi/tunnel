// rea decompile_all
// name: main.configureAcceptedTCPChoice
// address: 0x6e49e0
// body: available
// range: 0x6e49e0-0x6e4bb4 inclusive
// range: 0x6e4bb6-0x6e4be7 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6e4bb0 to 0x41ca00 runtime.panicdottypeI (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_configureAcceptedTCPChoice(net_Conn conn,string choice,error ~r0)

{
  undefined1 auVar1 [16];
  undefined **in_RAX;
  int extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  sdword *in_RCX;
  undefined **ppuVar2;
  int *in_RBX;
  undefined **have;
  void *in_RDI;
  net_rawConn *c;
  int unaff_R14;
  int in_XMM15_Qa;
  uint in_XMM15_Qb;
  undefined1 uStack0000000000000000;
  net_Conn in_stack_ffffffffffffffb0;
  string in_stack_ffffffffffffffc0;
  net_rawConn local_20;
  func_uintptr_ *local_18;
  int local_10;
  
                    /* Unresolved local var: error socketErr@[???]
                       Unresolved local var: syscall.RawConn raw@[???]
                       Unresolved local var: error err@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (((in_RDI != (void *)0x0) &&
      (((in_RDI != (void *)0x5 || (*in_RCX != 0x69627563)) || ((char)in_RCX[1] != 'c')))) &&
     (((in_RDI != (void *)0x3 || ((short)*in_RCX != 0x6262)) || (*(char *)((int)in_RCX + 2) != 'r'))
     )) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_01[1] = 0x1d;
    *extraout_RAX_01 = &DAT_007658d3;
    return;
  }
  if (in_RAX != &PTR_DAT_00ad4948) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_00[1] = 0x1f;
    *extraout_RAX_00 = &DAT_00766b7b;
    return;
  }
  if (*in_RBX == 0) {
    ppuVar2 = &PTR_DAT_00ad1058;
    have = (undefined **)0x0;
    c = (net_rawConn *)0x0;
  }
  else {
    local_20.fd = (net_netFD *)*in_RBX;
    ppuVar2 = (undefined **)0x0;
    have = &PTR_DAT_00ad35f0;
    c = &local_20;
  }
  if (ppuVar2 != (undefined **)0x0) {
    return;
  }
  local_18 = main_configureAcceptedTCPChoice_func1;
  local_10 = (int)register0x00000020 + -0x30;
  if (have != &PTR_DAT_00ad35f0) {
                    /* WARNING: Subroutine does not return */
    runtime_panicdottypeI
              ((internal_abi_ITab *)have,(internal_abi_Type *)&DAT_00a4bf08,
               (internal_abi_Type *)&DAT_00a95ec0);
  }
  net___rawConn__Control(c,&local_18,in_stack_ffffffffffffffb0);
  if (extraout_RAX != 0) {
    return;
  }
  if (in_XMM15_Qa == 0) {
    auVar1._8_8_ = 0;
    auVar1._0_8_ = in_XMM15_Qb;
    main_configureTCPCongestion
              (in_stack_ffffffffffffffb0,in_stack_ffffffffffffffc0,(error)(auVar1 << 0x40));
    return;
  }
  return;
}

