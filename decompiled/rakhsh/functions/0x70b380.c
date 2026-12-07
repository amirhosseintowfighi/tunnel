// rea decompile_all
// name: pxcloud-next/internal/socketbuffer::pxcloud-next/internal/socketbuffer.configure
// address: 0x70b380
// body: available
// range: 0x70b380-0x70b59a inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a61e28 "Flags: []"}
   Golang source: pxcloud-next/internal/socketbuffer/receive_linux.go:38
   Golang stacktrace signature: func pxcloud-next/internal/socketbuffer.configure(8, 8) ??? */

undefined1  [24]
pxcloud-next/internal/socketbuffer::pxcloud_next_internal_socketbuffer_configure
          (undefined8 *param_1,undefined8 *param_2)

{
  error eVar1;
  undefined1 auVar2 [24];
  uint val;
  int iVar3;
  errors_errorString *peVar4;
  uint64 val_00;
  undefined8 extraout_RCX;
  undefined1 auVar5 [24];
  unsafe_Pointer extraout_RCX_00;
  undefined1 auVar6 [24];
  undefined1 auVar7 [24];
  int extraout_RBX;
  error_itab *extraout_RBX_00;
  internal_abi_Type *piVar8;
  undefined8 uVar9;
  undefined1 auVar10 [16];
  string format;
  error eVar11;
  string format_00;
  error eVar12;
  __any a;
  __any a_00;
  undefined1 uStack0000000000000000;
  undefined8 *puStack0000000000000008;
  undefined8 *puStack0000000000000010;
  internal_abi_Type *local_38;
  unsafe_Pointer pvStack_30;
  internal_abi_Type *local_28;
  unsafe_Pointer pvStack_20;
  internal_abi_Type *local_18;
  undefined8 uStack_10;
  
  piVar8 = (internal_abi_Type *)0x0;
  uVar9 = 0;
  puStack0000000000000008 = param_1;
  puStack0000000000000010 = param_2;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  auVar10 = (*(code *)*puStack0000000000000008)(8,0x200000);
  if (auVar10._0_8_ != 0) {
    auVar2._16_8_ = 0;
    auVar2._0_16_ = auVar10;
    return auVar2 << 0x40;
  }
  (*(code *)*puStack0000000000000010)();
  if (extraout_RBX != 0) {
    auVar7._8_8_ = extraout_RBX;
    auVar7._0_8_ = val;
    auVar7._16_8_ = extraout_RCX;
    return auVar7;
  }
  if (0x3fffff < (int)val) {
    return ZEXT824(val);
  }
  auVar10 = (*(code *)*puStack0000000000000008)(0x21,0x200000);
  iVar3 = auVar10._0_8_;
  if (iVar3 == 0) {
    (*(code *)*puStack0000000000000010)();
    eVar1.data = extraout_RCX_00;
    eVar1.tab = extraout_RBX_00;
    eVar12.data = extraout_RCX_00;
    eVar12.tab = extraout_RBX_00;
    if ((extraout_RBX_00 == (error_itab *)0x0) && (eVar12 = eVar1, (int)val_00 < 0x400000)) {
      local_38 = piVar8;
      pvStack_30 = (unsafe_Pointer)uVar9;
      pvStack_30 = runtime::runtime_convT64(val_00);
      local_38 = &int___Int_type;
      format_00.len = 0x3d;
      format_00.str = "receive buffer remains clamped to %d bytes (Linux accounting)";
      a_00.len = 1;
      a_00.array = (any *)&local_38;
      a_00.cap = 1;
      eVar12 = fmt::fmt_errorf(format_00,a_00);
      if (eVar12.tab == (error_itab *)0x0) {
        peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
        (peVar4->s).len = 0x3d;
        (peVar4->s).str = "receive buffer remains clamped to %d bytes (Linux accounting)";
        eVar12.data = peVar4;
        eVar12.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
      }
    }
    auVar6._8_8_ = eVar12.tab;
    auVar6._0_8_ = val_00;
    auVar6._16_8_ = eVar12.data;
    return auVar6;
  }
  local_28 = piVar8;
  pvStack_20 = (unsafe_Pointer)uVar9;
  local_18 = piVar8;
  uStack_10 = uVar9;
  pvStack_20 = runtime::runtime_convT64(val);
  local_28 = &int___Int_type;
  if (iVar3 == 0) {
    local_18 = (internal_abi_Type *)0x0;
  }
  else {
    local_18 = *(internal_abi_Type **)(iVar3 + 8);
  }
  format.len = 0x39;
  format.str = "receive buffer clamped to %d bytes (Linux accounting): %w";
  a.len = 2;
  a.array = (any *)&local_28;
  a.cap = 2;
  uStack_10 = auVar10._8_8_;
  eVar11 = fmt::fmt_errorf(format,a);
  if (eVar11.tab == (error_itab *)0x0) {
    peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar4->s).len = 0x39;
    (peVar4->s).str = "receive buffer clamped to %d bytes (Linux accounting): %w";
    eVar11.data = peVar4;
    eVar11.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  }
  auVar5._8_8_ = eVar11.tab;
  auVar5._0_8_ = val;
  auVar5._16_8_ = eVar11.data;
  return auVar5;
}

