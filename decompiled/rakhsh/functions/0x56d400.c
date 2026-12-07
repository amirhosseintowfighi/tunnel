// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.number
// address: 0x56d400
// body: available
// range: 0x56d400-0x56d4b2 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a2a4f8 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:129
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.number(8, struct? {8, 8}) ???
    */

multireturn_int64_error_
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_number
          (internal_runtime_maps_Map *param_1,char *param_2,int param_3)

{
  int *piVar1;
  errors_errorString *peVar2;
  multireturn_int64_error_ mVar3;
  string ky;
  undefined1 uStack0000000000000000;
  char *pcStack0000000000000010;
  
  pcStack0000000000000010 = param_2;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  ky.len = param_3;
  ky.str = pcStack0000000000000010;
  piVar1 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,param_1,ky);
  if ((internal_abi_Type *)*piVar1 == &encoding/json::encoding_json_Number___String_type) {
    mVar3 = strconv::strconv_ParseInt(*(string *)piVar1[1],10,0x40);
    return mVar3;
  }
  peVar2 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar2->s).len = 0x16;
  (peVar2->s).str = &DAT_0082587e;
  mVar3._0_16_ = ZEXT816(0x83d800) << 0x40;
  mVar3.~r1.data = peVar2;
  return mVar3;
}

