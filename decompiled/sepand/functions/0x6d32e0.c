// rea decompile_all
// name: main.discardTun
// address: 0x6d32e0
// body: available
// range: 0x6d32e0-0x6d3446 inclusive
// range: 0x6d3448-0x6d3465 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d3442 to 0x41ca00 runtime.panicdottypeI (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_discardTun(os_File *file,int mtu,int ~r0,error ~r1)

{
  undefined **have;
  undefined1 *extraout_RAX;
  int extraout_RAX_00;
  internal_abi_ITab *piVar1;
  os_rawConn *c;
  void *in_RDI;
  void *extraout_RDI;
  int unaff_R14;
  error in_stack_ffffffffffffff58;
  uintptr ~r0_itab;
  int dropped;
  uint local_80;
  undefined1 local_78 [32];
  uint8 *~r0_data;
  undefined1 local_50 [16];
  os_rawConn local_40;
  func_uintptr_ *local_38;
  undefined1 *local_30;
  undefined1 *local_28;
  uint local_20;
  uint local_18;
  int *local_10;
  
                    /* Unresolved local var: error readErr@[???]
                       Unresolved local var: syscall.RawConn raw@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: []uint8 buffer@[???] */
  while (&local_28 <= *(undefined1 ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI;
  }
                    /* Unresolved local var: error err@[???] */
  if (file == (os_File *)0x0) {
    piVar1 = os_ErrInvalid.tab;
  }
  else {
    piVar1 = (internal_abi_ITab *)0x0;
  }
  if (piVar1 == (internal_abi_ITab *)0x0) {
    piVar1 = (internal_abi_ITab *)0x0;
    have = &PTR_DAT_00ad3620;
    c = &local_40;
    local_40.file = file;
  }
  else {
    have = (undefined **)0x0;
    c = (os_rawConn *)0x0;
  }
  if (piVar1 != (internal_abi_ITab *)0x0) {
    return;
  }
  dropped = 0;
  local_20 = mtu + 1;
  if (local_20 < 0x21) {
    local_28 = local_78;
  }
  else {
    local_80 = local_20;
    ~r0_data = (uint8 *)c;
    runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,local_20,local_20,in_RDI);
    local_20 = local_80;
    local_28 = extraout_RAX;
    c = (os_rawConn *)~r0_data;
  }
  local_38 = main_discardTun_func1;
  local_30 = local_50;
  local_10 = &dropped;
  local_18 = local_20;
  if (have != &PTR_DAT_00ad3620) {
                    /* WARNING: Subroutine does not return */
    runtime_panicdottypeI
              ((internal_abi_ITab *)have,(internal_abi_Type *)&DAT_00a4e8e8,
               (internal_abi_Type *)&DAT_00a95ec0);
  }
  os___rawConn__Control(c,&local_38,in_stack_ffffffffffffff58);
  if (extraout_RAX_00 == 0) {
    return;
  }
  return;
}

