// rea decompile_all
// name: main.configureTCPCongestion
// address: 0x6e4c00
// body: available
// range: 0x6e4c00-0x6e4dbd inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_configureTCPCongestion(net_Conn conn,string choice,error ~r0)

{
  undefined **in_RAX;
  undefined **ppuVar1;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  func______uint8__error_ **in_RCX;
  int *in_RBX;
  func_string__error **in_RDI;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  string in_stack_ffffffffffffff98;
  error in_stack_ffffffffffffffa8;
  int local_40;
  code *local_38;
  undefined **local_30;
  int *local_28;
  code *local_20;
  undefined **local_18;
  int *local_10;
  
                    /* Unresolved local var: syscall.RawConn raw@[???]
                       Unresolved local var: error err@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (in_RDI != (func_string__error **)0x0) {
    if ((((in_RDI != (func_string__error **)0x5) || (*(sdword *)in_RCX != 0x69627563)) ||
        (*(char *)((int)in_RCX + 4) != 'c')) &&
       (((in_RDI != (func_string__error **)0x3 || (*(short *)in_RCX != 0x6262)) ||
        (*(char *)((int)in_RCX + 2) != 'r')))) {
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
      extraout_RAX_00[1] = 0x1d;
      *extraout_RAX_00 = &DAT_007658d3;
      return;
    }
    if (in_RDI != (func_string__error **)0x0) {
      if (in_RAX != &PTR_DAT_00ad4948) {
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
        extraout_RAX[1] = 0x1f;
        *extraout_RAX = &DAT_00766b7b;
        return;
      }
      if (*in_RBX == 0) {
        ppuVar1 = &PTR_DAT_00ad1058;
        local_30 = (undefined **)0x0;
        local_28 = (int *)0x0;
      }
      else {
        local_40 = *in_RBX;
        ppuVar1 = (undefined **)0x0;
        local_30 = &PTR_DAT_00ad35f0;
        local_28 = &local_40;
      }
      if (ppuVar1 == (undefined **)0x0) {
        local_20 = main_configureTCPCongestion_func1;
        local_38 = main_configureTCPCongestion_func2;
        local_18 = local_30;
        local_10 = local_28;
        main_applyTCPCongestion
                  (in_stack_ffffffffffffff98,in_RCX,in_RDI,
                   (func____string__error_ **)&PTR_main_readAvailableTCPCongestion_00ad4e60,
                   in_stack_ffffffffffffffa8);
        return;
      }
      return;
    }
  }
  return;
}

