// rea decompile_all
// name: main.(*Router).Send.func1
// address: 0x6e5ea0
// body: available
// range: 0x6e5ea0-0x6e5fce inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Unknown calling convention -- yet parameter storage is locked */

void main___Router__Send_func1(void)

{
  internal_abi_ITab *~r0;
  undefined8 uVar1;
  undefined8 extraout_RAX;
  int extraout_RAX_00;
  int extraout_RAX_01;
  undefined8 extraout_RCX;
  int unaff_RDX;
  uint uVar2;
  undefined8 extraout_RBX;
  int iVar3;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  time_Time in_stack_ffffffffffffffc0;
  uintptr output_itab;
  uint8 *output_data;
  
                    /* Unresolved local var: io.Writer output@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  ~r0 = *(internal_abi_ITab **)(unaff_RDX + 8);
  uVar1 = *(undefined8 *)(unaff_RDX + 0x10);
                    /* Unresolved local var: interface_{_SetWriteDeadline(time.Time)_error_}
                       deadline@[???] */
  if (~r0 == (internal_abi_ITab *)0x0) {
    iVar3 = 0;
  }
  else {
    uVar2 = (uint)~r0->Hash;
    do {
      iVar3 = (uVar2 & *(uint *)main__typeAssert_1) * 0x10;
      if (*(internal_abi_Type **)(main__typeAssert_1 + iVar3 + 8) == ~r0->Type) {
        iVar3 = *(int *)(main__typeAssert_1 + iVar3 + 0x10);
        goto LAB_006e5ee0;
      }
      uVar2 = uVar2 + 1;
    } while (*(internal_abi_Type **)(main__typeAssert_1 + iVar3 + 8) != (internal_abi_Type *)0x0);
    runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_1,~r0->Type,~r0);
    iVar3 = extraout_RAX_01;
  }
LAB_006e5ee0:
  if (iVar3 == 0) {
    iVar3 = 0;
                    /* Unresolved local var: io.Closer closer@[???] */
    if (~r0 != (internal_abi_ITab *)0x0) {
      uVar2 = (uint)~r0->Hash;
      do {
        iVar3 = (uVar2 & *(uint *)main__typeAssert_2) * 0x10;
        if (*(internal_abi_Type **)(main__typeAssert_2 + iVar3 + 8) == ~r0->Type) {
          iVar3 = *(int *)(main__typeAssert_2 + iVar3 + 0x10);
          goto LAB_006e5f28;
        }
        uVar2 = uVar2 + 1;
      } while (*(internal_abi_Type **)(main__typeAssert_2 + iVar3 + 8) != (internal_abi_Type *)0x0);
      runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_2,~r0->Type,
                         (internal_abi_ITab *)main__typeAssert_2);
      iVar3 = extraout_RAX_00;
    }
LAB_006e5f28:
    if (iVar3 != 0) {
      (**(code **)(iVar3 + 0x18))(uVar1);
    }
  }
  else {
    time_Now(in_stack_ffffffffffffffc0);
    (**(code **)(iVar3 + 0x18))(uVar1,extraout_RAX,extraout_RBX,extraout_RCX);
  }
  return;
}

